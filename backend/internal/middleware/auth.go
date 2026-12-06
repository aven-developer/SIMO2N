package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"o2sn-backend/internal/models"
	"o2sn-backend/internal/response"
	"o2sn-backend/internal/services"
)

// UserContextKey adalah key dipakai buat menaruh user login di gin.Context,
// diambil lagi di handler lewat middleware.CurrentUser(c).
const UserContextKey = "current_user"

// AuthRequired — padanan middleware 'auth:sanctum'. Memvalidasi header
// "Authorization: Bearer {id}|{secret}", mencocokkan hash secret dengan
// yang tersimpan di collection personal_access_tokens, lalu memuat user
// terkait dan menaruhnya di context request.
func AuthRequired(db *mongo.Database) gin.HandlerFunc {
	tokens := db.Collection("personal_access_tokens")
	users := db.Collection("users")

	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		var raw string
		if header != "" && strings.HasPrefix(header, "Bearer ") {
			raw = strings.TrimPrefix(header, "Bearer ")
		} else {
			// Fallback untuk endpoint download (PDF/Excel) yang pakai window.open
			raw = c.Query("token")
		}

		if raw == "" {
			response.Error(c, http.StatusUnauthorized, "Silakan login terlebih dahulu.", nil)
			c.Abort()
			return
		}

		parts := strings.SplitN(raw, "|", 2)
		if len(parts) != 2 {
			response.Error(c, http.StatusUnauthorized, "Token tidak valid.", nil)
			c.Abort()
			return
		}

		tokenID, err := primitive.ObjectIDFromHex(parts[0])
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Token tidak valid.", nil)
			c.Abort()
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		var tok models.PersonalAccessToken
		if err := tokens.FindOne(ctx, bson.M{"_id": tokenID}).Decode(&tok); err != nil {
			response.Error(c, http.StatusUnauthorized, "Token tidak valid atau sudah kedaluwarsa.", nil)
			c.Abort()
			return
		}

		if tok.TokenHash != services.HashToken(parts[1]) {
			response.Error(c, http.StatusUnauthorized, "Token tidak valid.", nil)
			c.Abort()
			return
		}

		var user models.User
		if err := users.FindOne(ctx, bson.M{"_id": tok.UserID}).Decode(&user); err != nil {
			response.Error(c, http.StatusUnauthorized, "Akun tidak ditemukan.", nil)
			c.Abort()
			return
		}

		// last_used_at diperbarui best-effort, tidak fatal kalau gagal
		now := time.Now()
		_, _ = tokens.UpdateOne(ctx, bson.M{"_id": tokenID}, bson.M{"$set": bson.M{"last_used_at": now}})

		c.Set(UserContextKey, &user)
		c.Set("current_token_id", tokenID)
		c.Next()
	}
}

// CurrentUser mengambil user login dari context, dipakai di semua handler
// yang butuh $request->user() versi Laravel.
func CurrentUser(c *gin.Context) *models.User {
	v, ok := c.Get(UserContextKey)
	if !ok {
		return nil
	}
	return v.(*models.User)
}
