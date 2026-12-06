package handlers

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/smtp"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"

	"o2sn-backend/internal/middleware"
	"o2sn-backend/internal/models"
	"o2sn-backend/internal/response"
	"o2sn-backend/internal/services"
)

type registerRequest struct {
	Nama     string `json:"nama" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Role     string `json:"role" binding:"required"`
	Instansi string `json:"instansi" binding:"required"`
}

// Register — POST /api/v1/register
func (h *Handler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid.", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	// Cek apakah email sudah terdaftar
	count, _ := h.DB.Collection("users").CountDocuments(ctx, bson.M{"email": req.Email})
	if count > 0 {
		response.Error(c, http.StatusConflict, "Email sudah terdaftar.", nil)
		return
	}

	// Cek apakah email itu domain asli (memiliki MX record)
	emailParts := strings.Split(req.Email, "@")
	if len(emailParts) != 2 {
		response.Error(c, http.StatusUnprocessableEntity, "Format email tidak valid.", nil)
		return
	}
	mxRecords, err := net.LookupMX(emailParts[1])
	if err != nil || len(mxRecords) == 0 {
		response.Error(c, http.StatusUnprocessableEntity, "Domain email tidak valid atau tidak bisa menerima email. Harap gunakan email asli.", nil)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memproses kata sandi.", nil)
		return
	}

	var mappedRole string
	var sekolahID *primitive.ObjectID

	if req.Role == "operator_sekolah" {
		mappedRole = "sekolah"
		
		// Buat entitas Sekolah baru
		newSekolah := models.Sekolah{
			ID:          primitive.NewObjectID(),
			NamaSekolah: req.Instansi,
			Npsn:        fmt.Sprintf("TEMP-%d", time.Now().UnixNano()), // Hindari duplicate key error
		}
		
		if _, err := h.DB.Collection("sekolah").InsertOne(ctx, newSekolah); err != nil {
			log.Printf("[ERROR] Gagal membuat data sekolah: %v", err)
			response.Error(c, http.StatusInternalServerError, "Gagal membuat data sekolah.", nil)
			return
		}
		
		sekolahID = &newSekolah.ID
	} else if req.Role == "admin_verifikator" {
		mappedRole = "verifikator"
	} else if req.Role == "admin_provinsi" {
		mappedRole = "admin_provinsi"
	} else {
		response.Error(c, http.StatusUnprocessableEntity, "Role tidak valid.", nil)
		return
	}

	newUser := models.User{
		ID:        primitive.NewObjectID(),
		Nama:      req.Nama,
		Email:     req.Email,
		Password:  string(hashedPassword),
		Role:      mappedRole,
		SekolahID: sekolahID,
	}

	if _, err := h.DB.Collection("users").InsertOne(ctx, newUser); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat pengguna baru.", nil)
		return
	}

	// Buat OTP
	otpCode, _ := rand.Int(rand.Reader, big.NewInt(900000))
	otpString := fmt.Sprintf("%06d", otpCode.Int64()+100000)

	newOtp := models.Otp{
		ID:        primitive.NewObjectID(),
		Email:     newUser.Email,
		Code:      otpString,
		ExpiresAt: time.Now().Add(15 * time.Minute),
	}

	if _, err := h.DB.Collection("otps").InsertOne(ctx, newOtp); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat kode verifikasi.", nil)
		return
	}

	sendOTP(newUser.Email, otpString)

	log.Printf("[AUDIT] Pendaftaran akun baru (Menunggu OTP): email=%s role=%s", newUser.Email, newUser.Role)

	response.Success(c, http.StatusCreated, gin.H{
		"pesan": "Akun berhasil dibuat. Silakan cek email Anda untuk kode verifikasi.",
		"user": gin.H{
			"email": newUser.Email,
		},
	})
}

func sendOTP(email, code string) {
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")
	smtpUser := os.Getenv("SMTP_USER")
	smtpPass := os.Getenv("SMTP_PASS")

	if smtpHost == "" || smtpUser == "" {
		// Jika SMTP belum disetting, kita cetak saja di console (mode mock)
		log.Printf("==================================================")
		log.Printf("[MOCK EMAIL] SMTP belum disetting di .env")
		log.Printf("[MOCK EMAIL] Mengirim OTP ke %s", email)
		log.Printf("[MOCK EMAIL] Kode OTP Anda: %s", code)
		log.Printf("==================================================")
		return
	}

	auth := smtp.PlainAuth("", smtpUser, smtpPass, smtpHost)
	from := smtpUser
	to := []string{email}

	subject := "Subject: Kode Verifikasi Pendaftaran SIMO2SN\r\n"
	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"
	
	htmlBody := fmt.Sprintf(`
	<div style="font-family: Arial, sans-serif; padding: 20px; border: 1px solid #ddd; max-width: 500px;">
		<h2 style="color: #1a365d;">Verifikasi Email Anda</h2>
		<p>Terima kasih telah mendaftar di <b>SIMO2SN Provinsi</b>.</p>
		<p>Gunakan kode OTP 6 angka berikut untuk mengaktifkan akun Anda:</p>
		<div style="background: #f8f9fa; padding: 15px; text-align: center; font-size: 24px; font-weight: bold; letter-spacing: 5px; margin: 20px 0;">
			%s
		</div>
		<p>Kode ini hanya berlaku selama 15 menit.</p>
		<hr>
		<p style="font-size: 12px; color: #888;">Jika Anda tidak merasa mendaftar, abaikan saja email ini.</p>
	</div>
	`, code)

	msg := []byte(subject + mime + htmlBody)

	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, to, msg)
	if err != nil {
		log.Printf("[ERROR] Gagal mengirim email OTP ke %s: %v", email, err)
	} else {
		log.Printf("[INFO] Berhasil mengirim email OTP ke %s", email)
	}
}

type verifyOtpRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required,len=6"`
}

// VerifyOTP — POST /api/v1/verify-otp
func (h *Handler) VerifyOTP(c *gin.Context) {
	var req verifyOtpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid.", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var otp models.Otp
	err := h.DB.Collection("otps").FindOne(ctx, bson.M{"email": req.Email, "code": req.Code}).Decode(&otp)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Kode OTP salah atau tidak ditemukan.", nil)
		return
	}

	if time.Now().After(otp.ExpiresAt) {
		response.Error(c, http.StatusBadRequest, "Kode OTP sudah kedaluwarsa.", nil)
		return
	}

	// Update user status
	now := time.Now()
	res := h.DB.Collection("users").FindOneAndUpdate(
		ctx,
		bson.M{"email": req.Email},
		bson.M{"$set": bson.M{"email_verified_at": now}},
	)
	if res.Err() != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memverifikasi pengguna.", nil)
		return
	}

	// Ambil user updated
	var user models.User
	h.DB.Collection("users").FindOne(ctx, bson.M{"email": req.Email}).Decode(&user)

	// Hapus OTP
	h.DB.Collection("otps").DeleteOne(ctx, bson.M{"_id": otp.ID})

	// Buat sesi / auto login
	plain, err := services.GeneratePlainToken()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Berhasil verifikasi, tapi gagal membuat token sesi.", nil)
		return
	}

	tok := models.PersonalAccessToken{
		UserID:    user.ID,
		Name:      "web-session",
		TokenHash: services.HashToken(plain),
		CreatedAt: time.Now(),
	}
	result, err := h.DB.Collection("personal_access_tokens").InsertOne(ctx, tok)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Berhasil verifikasi, tapi gagal membuat token sesi.", nil)
		return
	}

	tokenID := result.InsertedID.(primitive.ObjectID).Hex()
	fullToken := services.FormatBearerToken(tokenID, plain)

	response.Success(c, http.StatusOK, gin.H{
		"token": fullToken,
		"user":  buildUserResponse(ctx, h.DB, &user),
	})
}

type resendOtpRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// ResendOTP — POST /api/v1/resend-otp
func (h *Handler) ResendOTP(c *gin.Context) {
	var req resendOtpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid.", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var user models.User
	if err := h.DB.Collection("users").FindOne(ctx, bson.M{"email": req.Email}).Decode(&user); err != nil {
		response.Error(c, http.StatusNotFound, "Pengguna tidak ditemukan.", nil)
		return
	}

	if user.EmailVerifiedAt != nil {
		response.Error(c, http.StatusBadRequest, "Akun sudah diverifikasi.", nil)
		return
	}

	// Hapus OTP lama jika ada
	h.DB.Collection("otps").DeleteMany(ctx, bson.M{"email": req.Email})

	otpCode, _ := rand.Int(rand.Reader, big.NewInt(900000))
	otpString := fmt.Sprintf("%06d", otpCode.Int64()+100000)

	newOtp := models.Otp{
		ID:        primitive.NewObjectID(),
		Email:     req.Email,
		Code:      otpString,
		ExpiresAt: time.Now().Add(15 * time.Minute),
	}
	h.DB.Collection("otps").InsertOne(ctx, newOtp)

	sendOTP(req.Email, otpString)

	response.Success(c, http.StatusOK, gin.H{
		"pesan": "Kode OTP baru telah dikirim ke email Anda.",
	})
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Login — POST /api/v1/login — padanan AuthController::login().
func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid.", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var user models.User
	if err := h.DB.Collection("users").FindOne(ctx, bson.M{"email": req.Email}).Decode(&user); err != nil {
		log.Printf("[SECURITY] Login gagal: email=%q tidak ditemukan, IP=%s", req.Email, c.ClientIP())
		response.Error(c, http.StatusUnauthorized, "Email atau password salah.", nil)
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		log.Printf("[SECURITY] Login gagal: password salah untuk email=%q, IP=%s", req.Email, c.ClientIP())
		response.Error(c, http.StatusUnauthorized, "Email atau password salah.", nil)
		return
	}

	// Cek apakah email sudah diverifikasi (OTP)
	if user.EmailVerifiedAt == nil {
		log.Printf("[SECURITY] Login ditolak: email=%q belum diverifikasi, IP=%s", req.Email, c.ClientIP())
		c.JSON(http.StatusForbidden, gin.H{
			"status": "error",
			"pesan":  "Akun Anda belum diverifikasi. Silakan masukkan kode OTP yang dikirim ke email Anda.",
			"code":   "EMAIL_NOT_VERIFIED",
			"email":  user.Email,
		})
		return
	}

	// Buat sesi login
	plain, err := services.GeneratePlainToken()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat token sesi.", nil)
		return
	}

	tok := models.PersonalAccessToken{
		UserID:    user.ID,
		Name:      "web-session",
		TokenHash: services.HashToken(plain),
		CreatedAt: time.Now(),
	}
	result, err := h.DB.Collection("personal_access_tokens").InsertOne(ctx, tok)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat token sesi.", nil)
		return
	}

	tokenID := result.InsertedID.(primitive.ObjectID).Hex()
	fullToken := services.FormatBearerToken(tokenID, plain)

	log.Printf("[AUDIT] Login berhasil: email=%s role=%s IP=%s", user.Email, user.Role, c.ClientIP())

	response.Success(c, http.StatusOK, gin.H{
		"token": fullToken,
		"user":  buildUserResponse(ctx, h.DB, &user),
	})
}

// Logout — POST /api/v1/logout — padanan AuthController::logout().
func (h *Handler) Logout(c *gin.Context) {
	tokenIDVal, exists := c.Get("current_token_id")
	if !exists {
		response.Success(c, http.StatusOK, gin.H{"pesan": "Berhasil logout."})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	_, _ = h.DB.Collection("personal_access_tokens").DeleteOne(ctx, bson.M{"_id": tokenIDVal})

	response.Success(c, http.StatusOK, gin.H{"pesan": "Berhasil logout."})
}

// Me — GET /api/v1/me — padanan AuthController::me().
func (h *Handler) Me(c *gin.Context) {
	user := middleware.CurrentUser(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	response.Success(c, http.StatusOK, gin.H{
		"user": buildUserResponse(ctx, h.DB, user),
	})
}

type fcmTokenRequest struct {
	FcmToken string `json:"fcm_token" binding:"required"`
}

// UpdateFcmToken — POST /api/v1/fcm-token — padanan AuthController::updateFcmToken().
func (h *Handler) UpdateFcmToken(c *gin.Context) {
	var req fcmTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid.", err.Error())
		return
	}

	user := middleware.CurrentUser(c)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	_, err := h.DB.Collection("users").UpdateOne(ctx, bson.M{"_id": user.ID}, bson.M{"$set": bson.M{"fcm_token": req.FcmToken}})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan token notifikasi.", nil)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"pesan": "Token notifikasi tersimpan."})
}

func buildUserResponse(ctx context.Context, db *mongo.Database, user *models.User) gin.H {
	instansi := "-"
	if user.SekolahID != nil {
		var sekolah models.Sekolah
		if err := db.Collection("sekolah").FindOne(ctx, bson.M{"_id": user.SekolahID}).Decode(&sekolah); err == nil {
			instansi = sekolah.NamaSekolah
		}
	} else if user.IsAdminProvinsi() || user.IsVerifikator() {
		instansi = "Dinas Pendidikan Provinsi"
	}

	return gin.H{
		"id":                         user.ID.Hex(),
		"nama":                       user.Nama,
		"email":                      user.Email,
		"role":                       user.Role,
		"sekolah_id":                 hexOrNil(user.SekolahID),
		"foto_profil":                user.FotoProfil,
		"nama_sekolah_atau_instansi": instansi,
	}
}

// ChangePassword — PUT /api/v1/user/password
func (h *Handler) ChangePassword(c *gin.Context) {
	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid. Pastikan password baru minimal 6 karakter.", err.Error())
		return
	}

	user := middleware.CurrentUser(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	// Verify old password
	var dbUser models.User
	if err := h.DB.Collection("users").FindOne(ctx, bson.M{"_id": user.ID}).Decode(&dbUser); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memuat profil pengguna.", nil)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(req.OldPassword)); err != nil {
		response.Error(c, http.StatusUnauthorized, "Password lama salah.", nil)
		return
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengamankan password baru.", nil)
		return
	}

	_, err = h.DB.Collection("users").UpdateOne(ctx, bson.M{"_id": user.ID}, bson.M{"$set": bson.M{"password": string(hashedPassword)}})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan password baru.", nil)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"pesan": "Password berhasil diubah."})
}

// UpdateProfile — POST /api/v1/user/profile
func (h *Handler) UpdateProfile(c *gin.Context) {
	nama := c.PostForm("nama")
	if strings.TrimSpace(nama) == "" {
		response.Error(c, http.StatusUnprocessableEntity, "Nama tidak boleh kosong.", nil)
		return
	}

	user := middleware.CurrentUser(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	updateData := bson.M{"nama": nama}

	// Cek apakah ada file foto_profil yang diupload
	file, err := c.FormFile("foto_profil")
	if err == nil {
		// Validasi tipe file
		if !strings.HasPrefix(file.Header.Get("Content-Type"), "image/") {
			response.Error(c, http.StatusBadRequest, "File harus berupa gambar.", nil)
			return
		}

		// Buat direktori jika belum ada
		destDir := filepath.Join(h.UploadDir, "profil")
		if err := os.MkdirAll(destDir, os.ModePerm); err != nil {
			response.Error(c, http.StatusInternalServerError, "Gagal membuat direktori upload.", nil)
			return
		}

		// Generate nama file unik
		filename := fmt.Sprintf("%s_%d_%s", user.ID.Hex(), time.Now().Unix(), file.Filename)
		destPath := filepath.Join(destDir, filename)

		// Simpan file
		if err := c.SaveUploadedFile(file, destPath); err != nil {
			response.Error(c, http.StatusInternalServerError, "Gagal menyimpan file gambar.", nil)
			return
		}

		// Set URL relatif foto profil (ini akan dilayani oleh router static /storage)
		updateData["foto_profil"] = fmt.Sprintf("/storage/profil/%s", filename)
	}

	_, err = h.DB.Collection("users").UpdateOne(ctx, bson.M{"_id": user.ID}, bson.M{"$set": updateData})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memperbarui profil.", nil)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"pesan": "Profil berhasil diperbarui."})
}
