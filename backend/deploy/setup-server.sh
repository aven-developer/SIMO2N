#!/bin/bash
# ============================================================
# SKRIP DEPLOYMENT SIMO2SN — Jalankan di Server VPS Ubuntu/Debian
# ============================================================
# Cara pakai:
#   1. Upload seluruh folder proyek ke server
#   2. chmod +x deploy/setup-server.sh
#   3. sudo bash deploy/setup-server.sh
# ============================================================

set -e

echo "============================================"
echo "  SIMO2SN Server Setup Script"
echo "============================================"

# ── 1. Update & Install Dependencies ────────────────────────
echo "[1/7] Menginstal dependensi..."
apt update && apt upgrade -y
apt install -y nginx certbot python3-certbot-nginx ufw gnupg curl wget

# ── 2. Install MongoDB 7.0 ─────────────────────────────────
echo "[2/7] Menginstal MongoDB..."
if ! command -v mongod &> /dev/null; then
    curl -fsSL https://www.mongodb.org/static/pgp/server-7.0.asc | \
        gpg -o /usr/share/keyrings/mongodb-server-7.0.gpg --dearmor
    echo "deb [ signed-by=/usr/share/keyrings/mongodb-server-7.0.gpg ] https://repo.mongodb.org/apt/ubuntu jammy/mongodb-org/7.0 multiverse" | \
        tee /etc/apt/sources.list.d/mongodb-org-7.0.list
    apt update
    apt install -y mongodb-org
    systemctl start mongod
    systemctl enable mongod
    echo "MongoDB terinstal."
else
    echo "MongoDB sudah terinstal, dilewati."
fi

# ── 3. Setup MongoDB Auth ───────────────────────────────────
echo "[3/7] Membuat user MongoDB dengan hak akses terbatas..."
echo ""
echo "  Masukkan password untuk user database 'o2sn_user':"
read -s MONGO_PASS
echo ""

mongosh --quiet <<EOF
use o2sn_provinsi
db.createUser({
  user: "o2sn_user",
  pwd: "$MONGO_PASS",
  roles: [{ role: "readWrite", db: "o2sn_provinsi" }]
})
EOF

# Aktifkan autentikasi MongoDB
if ! grep -q "authorization: enabled" /etc/mongod.conf; then
    sed -i 's/#security:/security:\n  authorization: enabled/' /etc/mongod.conf
    systemctl restart mongod
    echo "MongoDB auth diaktifkan."
fi

# ── 4. Firewall (UFW) ──────────────────────────────────────
echo "[4/7] Mengatur firewall..."
ufw default deny incoming
ufw default allow outgoing
ufw allow ssh
ufw allow 80/tcp     # HTTP
ufw allow 443/tcp    # HTTPS
# Port 27017 (MongoDB) TIDAK dibuka ke publik!
ufw --force enable
echo "Firewall aktif. Port 27017 (MongoDB) DIBLOKIR dari publik."

# ── 5. Install Go ──────────────────────────────────────────
echo "[5/7] Menginstal Go..."
if ! command -v go &> /dev/null; then
    wget -q https://go.dev/dl/go1.22.5.linux-amd64.tar.gz
    rm -rf /usr/local/go
    tar -C /usr/local -xzf go1.22.5.linux-amd64.tar.gz
    rm go1.22.5.linux-amd64.tar.gz
    echo 'export PATH=$PATH:/usr/local/go/bin' >> /etc/profile
    source /etc/profile
    echo "Go $(go version) terinstal."
else
    echo "Go sudah terinstal: $(go version)"
fi

# ── 6. Setup Nginx ─────────────────────────────────────────
echo "[6/7] Mengatur Nginx..."
cp deploy/nginx-simo2sn.conf /etc/nginx/sites-available/simo2sn
ln -sf /etc/nginx/sites-available/simo2sn /etc/nginx/sites-enabled/
rm -f /etc/nginx/sites-enabled/default
nginx -t && systemctl reload nginx
echo "Nginx dikonfigurasi."

# ── 7. Setup Systemd Service ───────────────────────────────
echo "[7/7] Membuat service systemd untuk backend..."
cat > /etc/systemd/system/simo2sn-api.service <<UNIT
[Unit]
Description=SIMO2SN Backend API (Go)
After=network.target mongod.service

[Service]
Type=simple
User=www-data
WorkingDirectory=/var/www/simo2sn/backend
ExecStart=/var/www/simo2sn/backend/simo2sn-server
Restart=always
RestartSec=5
EnvironmentFile=/var/www/simo2sn/backend/.env

[Install]
WantedBy=multi-user.target
UNIT

systemctl daemon-reload
echo "Service simo2sn-api.service dibuat."

echo ""
echo "============================================"
echo "  SETUP SELESAI!"
echo "============================================"
echo ""
echo "LANGKAH SELANJUTNYA:"
echo "  1. Salin folder backend ke /var/www/simo2sn/backend/"
echo "  2. Salin .env.production ke /var/www/simo2sn/backend/.env"
echo "     - Ganti PASSWORD_AMAN_ANDA dengan: $MONGO_PASS"
echo "     - Ganti IP-SERVER-ANDA dengan IP publik server"
echo "     - Generate APP_KEY: openssl rand -hex 32"
echo "  3. Build backend: cd /var/www/simo2sn/backend && go build -o simo2sn-server ./cmd/server"
echo "  4. Jalankan: systemctl start simo2sn-api && systemctl enable simo2sn-api"
echo "  5. Build frontend (npm run build) dan salin dist/ ke /var/www/simo2sn/frontend/dist/"
echo "  6. (Opsional) Jika punya domain: certbot --nginx -d domain-anda.go.id"
echo ""
