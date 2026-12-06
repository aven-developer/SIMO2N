import React, { useState, useEffect, useCallback, useMemo, useRef } from "react";
import { PieChart, Pie, Cell, Tooltip, ResponsiveContainer, BarChart, Bar, XAxis, YAxis, CartesianGrid, Legend } from "recharts";
import {
  LayoutDashboard,
  ClipboardList,
  ShieldCheck,
  Newspaper,
  UserCircle2,
  LogOut,
  UploadCloud,
  Plus,
  X,
  Trophy,
  Medal,
  Crown,
  CheckCircle2,
  XCircle,
  AlertTriangle,
  Clock,
  Loader2,
  ServerCrash,
  BarChart as BarChartIcon,
  PieChart as PieChartIcon,
  FileText,
  Settings,
  Database,
  SearchCheck,
  ListOrdered,
  Pencil,
  Trash2,
  GitMerge,
  ChevronLeft,
  ChevronRight,
  Search,
  School
} from "lucide-react";

// ---------------------------------------------------------------------------
// KONFIGURASI API
// Ganti sesuai alamat server Laravel Anda. Default cocok untuk `php artisan serve`.
// ---------------------------------------------------------------------------
const DEFAULT_API_BASE_URL = import.meta.env.VITE_API_BASE_URL || "/api/v1";

// ---------------------------------------------------------------------------
// TOKEN DESAIN
// ---------------------------------------------------------------------------
const C = {
  navy: "#0F4A8A", // Main Blue
  navyDeep: "#0B3866", // Darker Blue
  gold: "#F59E0B",
  goldSoft: "#FEF3C7",
  paper: "#F3F4F6", // Lighter gray for background
  card: "#FFFFFF",
  ink: "#111827",
  inkSoft: "#6B7280",
  line: "#E5E7EB",
  valid: "#10B981", // Green
  tidakValid: "#EF4444", // Red
  red: "#EF4444",
  kurang: "#F59E0B", // Yellow/Orange
  menunggu: "#9CA3AF", // Gray
};

const STATUS_META = {
  valid: { label: "Valid", color: C.valid, icon: CheckCircle2 },
  tidak_valid: { label: "Tidak Valid", color: C.tidakValid, icon: XCircle },
  kurang_syarat: { label: "Kurang Memenuhi Syarat", color: C.kurang, icon: AlertTriangle },
  perlu_verifikasi: { label: "Perlu Verifikasi Manual", color: "#F59E0B", icon: AlertTriangle },
  menunggu: { label: "Menunggu Verifikasi", color: C.menunggu, icon: Clock },
};

function hitungStatusLengkap(p) {
  const bersih = (s) => (s || "").replace(/-/g, "").trim();
  const namaOk = bersih(p.nama_lengkap || p.nama) !== "";
  const nisnOk = bersih(p.nisn) !== "";
  const nikOk = bersih(p.nik) !== "";
  const tglOk = !!p.tanggal_lahir && new Date(p.tanggal_lahir).getFullYear() >= 1900;
  const jkOk = bersih(p.jenis_kelamin) !== "";
  const sekOk = !!(p.sekolah_id || p.sekolah?._id || p.asal_sekolah);
  const cabOk = !!(p.cabang_lomba_id || p.cabang_lomba);
  const pelNama = bersih(p.pelatih?.nama_lengkap || p.pelatih_nama_lengkap);
  const pelNip = bersih(p.pelatih?.nip_nuptk || p.pelatih_nip_nuptk);
  const pelHp = bersih(p.pelatih?.no_hp || p.pelatih_no_hp);
  if (namaOk && nisnOk && nikOk && tglOk && jkOk && sekOk && cabOk && pelNama && pelNip && pelHp) return "valid";
  return "kurang_syarat";
}

function resolveStatus(p) {
  const st = p.status || p.status_verifikasi;
  if (st === "valid" || st === "tidak_valid") return st;
  if (st === "menunggu" || !st || st === "") return "menunggu";
  return hitungStatusLengkap(p);
}

// ---------------------------------------------------------------------------
// KOMPONEN KECIL
// ---------------------------------------------------------------------------
function Badge({ status }) {
  const meta = STATUS_META[status] || STATUS_META.menunggu;
  const Icon = meta.icon;
  return (
    <span
      style={{
        display: "inline-flex", alignItems: "center", gap: 6, padding: "4px 10px",
        borderRadius: 999, fontSize: 12.5, fontWeight: 600, color: meta.color,
        background: meta.color + "18", border: `1px solid ${meta.color}33`,
      }}
    >
      <Icon size={13} strokeWidth={2.5} />
      {meta.label}
    </span>
  );
}

function Field({ label, value, onChange, placeholder, required, type = "text" }) {
  return (
    <label style={{ display: "flex", flexDirection: "column", gap: 6 }}>
      <span style={{ fontSize: 13, fontWeight: 600, color: C.ink }}>
        {label} {required && <span style={{ color: C.tidakValid }}>*</span>}
      </span>
      <input
        type={type}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        style={{
          padding: "10px 12px", borderRadius: 8, border: `1px solid ${C.line}`,
          fontSize: 14, fontFamily: "inherit", outline: "none", background: "#fff",
        }}
        onFocus={(e) => (e.target.style.borderColor = C.navy)}
        onBlur={(e) => (e.target.style.borderColor = C.line)}
      />
    </label>
  );
}

function Card({ children, style }) {
  return <div style={{ background: C.card, border: `1px solid ${C.line}`, borderRadius: 14, ...style }}>{children}</div>;
}

function PrimaryButton({ children, onClick, style, type = "button", disabled }) {
  return (
    <button
      type={type}
      onClick={onClick}
      disabled={disabled}
      style={{
        background: disabled ? "#9AA5B8" : C.navy, color: "#fff", border: "none", borderRadius: 8,
        padding: "10px 18px", fontSize: 14, fontWeight: 600, cursor: disabled ? "not-allowed" : "pointer",
        display: "inline-flex", alignItems: "center", gap: 8, ...style,
      }}
    >
      {children}
    </button>
  );
}

function GhostButton({ children, onClick, style }) {
  return (
    <button
      onClick={onClick}
      style={{
        background: "transparent", color: C.navy, border: `1px solid ${C.line}`, borderRadius: 8,
        padding: "10px 18px", fontSize: 14, fontWeight: 600, cursor: "pointer",
        display: "inline-flex", alignItems: "center", gap: 8, ...style,
      }}
    >
      {children}
    </button>
  );
}

function MuatData({ label = "Memuat data..." }) {
  return (
    <div style={{ display: "flex", alignItems: "center", gap: 10, color: C.inkSoft, fontSize: 14, padding: "24px 0" }}>
      <Loader2 size={18} className="spin" />
      {label}
    </div>
  );
}

function PesanError({ pesan, onCoba }) {
  return (
    <Card style={{ padding: 20, display: "flex", alignItems: "center", gap: 12, borderColor: C.tidakValid + "55" }}>
      <ServerCrash size={22} color={C.tidakValid} />
      <div style={{ flex: 1 }}>
        <div style={{ fontWeight: 700, color: C.tidakValid, fontSize: 14 }}>Gagal memuat data</div>
        <div style={{ fontSize: 13, color: C.inkSoft, marginTop: 2 }}>{pesan}</div>
      </div>
      {onCoba && <GhostButton onClick={onCoba}>Coba Lagi</GhostButton>}
    </Card>
  );
}

// ---------------------------------------------------------------------------
// KLIEN API
// ---------------------------------------------------------------------------
function useApi(apiBaseUrl, token, onUnauthorized) {
  return useCallback(
    async (path, options = {}) => {
      let response;
      try {
        const isFormData = options.body instanceof FormData;
        const headers = {
          ...(token ? { Authorization: `Bearer ${token}` } : {}),
          ...(options.headers || {}),
        };
        
        if (!isFormData) {
          headers["Content-Type"] = "application/json";
          headers["Accept"] = "application/json";
        }

        response = await fetch(`${apiBaseUrl}${path}`, {
          ...options,
          headers,
        });
      } catch (jaringanError) {
        const isLocalIp = apiBaseUrl.includes("116.212.74.67") || apiBaseUrl.includes("sec-o2sn.online");
        const hint = isLocalIp
          ? ` URL server lama (${apiBaseUrl}) masih tersimpan. Hapus URL ini dari localStorage atau ubah di halaman login.`
          : ` Pastikan server backend sedang aktif.`;
        throw new Error(
          `Tidak bisa menghubungi server di ${apiBaseUrl}.${hint}`
        );
      }

      if (response.status === 401) {
        onUnauthorized?.();
        throw new Error("Sesi berakhir, silakan masuk kembali.");
      }

      const isJson = response.headers.get("content-type")?.includes("application/json");
      const body = isJson ? await response.json() : null;

      if (!response.ok) {
        const pesan = body?.pesan ?? body?.message ?? `Permintaan gagal (${response.status})`;
        const errObj = new Error(pesan);
        errObj.code = body?.code ?? body?.errors?.code;
        throw errObj;
      }

      return body;
    },
    [apiBaseUrl, token, onUnauthorized]
  );
}

// Helper: ekstrak array dari response paginated backend Go
// Backend mengembalikan: { status: "success", data: { current_page, data: [...], total } }
// atau kadang { status: "success", data: [...] }
function extractList(res) {
  if (!res) return [];
  // paginated: res.data.data adalah array
  if (res?.data?.data !== undefined) {
    return Array.isArray(res.data.data) ? res.data.data : [];
  }
  // flat array
  if (Array.isArray(res?.data)) return res.data;
  if (Array.isArray(res)) return res;
  return [];
}

// Podium dari hasil bagan resmi: Juara 1 (pemenang Final), runner-up
// (pecundang Final), dan Juara 3 (pemenang Perebutan Juara 3 di antara
// pecundang Semifinal). Mengembalikan null bila bagan belum selesai.

const generateRenangRounds = (peserta, waktuMode = true, skema = "seri8") => {
  if (!peserta || peserta.length === 0) return [];

  const HEAT = 8;
  const sorted = [...peserta].sort((a, b) => (a.nama_lengkap || "").localeCompare(b.nama_lengkap || ""));

  // Pembagian seri yang seimbang: maksimal 8 peserta/seri, selisih antar
  // seri maksimal 1 (mis. 66 peserta → 9 seri: 8,8,8,7,7,7,7,7,7).
  const pecahHeat = (pool) => {
    const jumlahHeat = Math.max(1, Math.ceil(pool.length / HEAT));
    const ukuranDasar = Math.floor(pool.length / jumlahHeat);
    const sisa = pool.length % jumlahHeat;
    const heats = [];
    let i = 0;
    for (let h = 0; h < jumlahHeat; h++) {
      const ukuran = ukuranDasar + (h < sisa ? 1 : 0);
      heats.push(pool.slice(i, i + ukuran));
      i += ukuran;
    }
    return heats;
  };

  // Skema "Langsung Final": semua peserta langsung bertanding 1 babak
  // (dibagi seri 8 bila lebih dari 8), pemenang = waktu terbaik keseluruhan.
  if (skema === "final_langsung") {
    return [{ namaBabak: "Final", heats: pecahHeat(sorted) }];
  }

  const namaBabakUntuk = (totalRounds, idx) => {
    if (idx === totalRounds - 1) return "Final";
    if (idx === 0) return "Penyisihan";
    if (idx === totalRounds - 2) return "Semifinal";
    return "Perempat Final";
  };

  const cariRiwayat = (p, namaBabak) =>
    (p?.riwayat_penilaian || []).find((x) => x && x.babak === namaBabak);

  // Jumlah babak menyesuaikan jumlah peserta: babak 1 SELALU Penyisihan
  // berisi SEMUA peserta (maks 8 peserta/seri). Makin banyak peserta, makin
  // banyak babak lanjutan sebelum Final (tidak pernah langsung Final).
  let totalRounds = sorted.length <= 8 ? 2 : sorted.length <= 64 ? 3 : sorted.length <= 512 ? 4 : 5;

  const rounds = [];
  let pool = sorted;

  for (let idx = 0; idx < totalRounds; idx++) {
    const namaBabak = namaBabakUntuk(totalRounds, idx);
    const heats = pecahHeat(pool).filter((h) => h.length > 0);
    rounds.push({ namaBabak, heats });

    if (idx === totalRounds - 1) break;

    // Jumlah yang lolos per seri: babak yang diikuti Final (Semifinal, atau
    // Penyisihan bila totalnya hanya 2 babak) meloloskan 2 terbaik per seri;
    // babak lainnya meloloskan 1 terbaik per seri. Waktu = terkecil menang.
    // PENTING: peserta TIDAK lanjut ke babak berikutnya sebelum juri memberi
    // nilai pada babak saat ini. Seri yang belum dinilai tidak menghasilkan
    // siapa pun; begitu nilai tersimpan, pemenang otomatis muncul di babak
    // berikutnya saat data dimuat ulang.
    const jmlLolos = idx === totalRounds - 2 ? 2 : 1;
    const winners = [];
    heats.forEach((heat) => {
      const denganNilai = heat
        .map((p) => {
          const r = cariRiwayat(p, namaBabak);
          // Peserta berstatus khusus (DNS/DNF/DQ) dikecualikan dari
          // kelolosan — dianggap tidak sah pada seri itu.
          return { p, t: r && !r.status_khusus ? r.total_nilai : undefined };
        })
        .filter((x) => x.t !== undefined && x.t !== null);
      if (denganNilai.length === 0) return;
      denganNilai.sort((a, b) => (waktuMode ? a.t - b.t : b.t - a.t));
      winners.push(...denganNilai.slice(0, jmlLolos).map((x) => x.p));
    });
    pool = winners;
  }

  return rounds;
};
function hitungPodium(matches, pesertaList, waktuMode, aspekList, isRenang = false) {
  if (isRenang) {
    if (!Array.isArray(pesertaList) || pesertaList.length === 0) return null;
    // Gunakan fungsi auto-generate bagan renang (dideklarasikan di bawah, tapi karena hoisting/scope, aman dipakai di sini atau bisa dipindah)
    // Tapi karena fungsi generateRenangRounds dideklarasikan dengan const di bawah, kita harus memindahkannya atau mengaksesnya setelah inisialisasi.
    // Untungnya React me-render setelah semuanya terdeklarasi.
    // Tapi untuk amannya, lebih baik kita panggil hitungPodium di dalam komponen saja.
    // Akan tetapi, hitungPodium ada di atas. Mari kita tulis ulang logika pembacaan final Renang secara ringkas di sini.
    const rounds = generateRenangRounds(pesertaList, waktuMode);
    if (!rounds || rounds.length < 2) return null;
    const finalRound = rounds[rounds.length - 1];
    if (!finalRound || finalRound.namaBabak !== "Final" || finalRound.heats.length === 0) return null;
    
    const finalHeat = finalRound.heats[0];
    const denganNilai = finalHeat
      .map(p => {
        const r = (p.riwayat_penilaian || []).find(x => x && x.babak === "Final");
        return { p, t: r && !r.status_khusus ? r.total_nilai : undefined };
      })
      .filter(x => x.t !== undefined && x.t !== null);
    
    if (denganNilai.length < 2) return null; // Final belum selesai dinilai
    
    denganNilai.sort((a, b) => (waktuMode ? a.t - b.t : b.t - a.t));
    return {
      juara1: denganNilai[0]?.p,
      runnerUp: denganNilai[1]?.p,
      juara3: denganNilai[2]?.p
    };
  }

    if (!Array.isArray(matches) || matches.length === 0) return null;
    let dbg = [];
    dbg.push("Matches count: " + matches.length);
    const aspeks = Array.isArray(aspekList) ? aspekList : [];
    const grouped = {};
    matches.forEach(mm => {
      const b = mm.babak || "Penyisihan";
      (grouped[b] = grouped[b] || []).push(mm);
    });
    
    const flatMatches = Object.values(grouped).flat();
    const finalMatches = flatMatches.filter(m => String(m.babak).toLowerCase().includes("final") && !String(m.babak).toLowerCase().includes("perempat") && !String(m.babak).toLowerCase().includes("semi"));
    
    finalMatches.sort((a, b) => {
      const aLower = String(a.babak).toLowerCase();
      const bLower = String(b.babak).toLowerCase();
      if (aLower.includes("juara 3") && !bLower.includes("juara 3")) return 1;
      if (!aLower.includes("juara 3") && bLower.includes("juara 3")) return -1;
      return 0;
    });

    const finalMatch = finalMatches[0] || null;
    dbg.push("finalMatch babak: " + (finalMatch ? finalMatch.babak : "null"));
    if (!finalMatch) return { debug: dbg.join(" | ") + " | NO FINAL MATCH" };
    
    const getPId = (p) => (p ? (p._id || p.id) : null);
    
    const getNilaiBabak = (pId, rawBabak) => {
      if (!pId) return null;
      const p = pesertaList.find(x => getPId(x) === pId);
      if (!p) return null;
      
      let targetBabak = rawBabak;
      const lowerB = String(rawBabak).toLowerCase();
      if (lowerB.includes("final")) {
        if (lowerB.includes("juara 3")) targetBabak = "Perebutan Juara 3";
        else targetBabak = "Final";
      } else if (lowerB.includes("juara 3")) {
        targetBabak = "Perebutan Juara 3";
      }

      const r = (p.riwayat_penilaian || []).find(x => x && x.babak === targetBabak);
      return (r && !r.status_khusus) ? r.total_nilai : null;
    };

    const tentukanPemenang = (match) => {
      if (match.pemenang) {
        dbg.push(`Ada pemenang dari DB untuk ${match.babak}: ${match.pemenang.nama_lengkap}`);
        return match.pemenang; // Dari DB
      }
      const id1 = getPId(match.peserta1);
      const id2 = getPId(match.peserta2);
      if (!id1 || !id2) return null;
      
      const n1 = getNilaiBabak(id1, match.babak);
      const n2 = getNilaiBabak(id2, match.babak);
      
      dbg.push(`tentukanPemenang ${match.babak}: p1=${match.peserta1.nama_lengkap}(${n1}), p2=${match.peserta2.nama_lengkap}(${n2}), waktuMode=${waktuMode}`);
      if (n1 === null || n2 === null || n1 === n2) return null;
      
      const p1Menang = waktuMode ? (n1 < n2) : (n1 > n2);
      return p1Menang ? match.peserta1 : match.peserta2;
    };
    
    const j1 = tentukanPemenang(finalMatch);
    if (!j1) return { debug: dbg.join(" | ") + " | J1 IS NULL" };
    
    const p1 = finalMatch.peserta1;
    const p2 = finalMatch.peserta2;
    const runnerUp = p1 && p2
      ? (getPId(p1) === getPId(j1) ? p2 : p1)
      : null;
      
    dbg.push(`Result -> J1: ${j1.nama_lengkap}, RU: ${runnerUp ? runnerUp.nama_lengkap : "null"}`);
    
    let juara3 = null;
    const p3Matches = flatMatches.filter(m => String(m.babak).toLowerCase().includes("juara 3"));
    const p3Match = p3Matches[0] || null;
    if (p3Match) {
      const p3Winner = tentukanPemenang(p3Match);
      if (p3Winner) juara3 = p3Winner;
    } 
    else if (grouped["Semifinal"] && grouped["Semifinal"].length === 2) {
      const sf = grouped["Semifinal"];
      const losers = sf.map(m => {
        const w = tentukanPemenang(m);
        if (!w || !m.peserta1 || !m.peserta2) return null;
        return getPId(w) === getPId(m.peserta1) ? m.peserta2 : m.peserta1;
      }).filter(Boolean);
      
      if (losers.length === 2) {
        const n1 = getNilaiBabak(getPId(losers[0]), "Semifinal");
        const n2 = getNilaiBabak(getPId(losers[1]), "Semifinal");
        if (n1 !== null && n2 !== null && n1 !== n2) {
          const l0Menang = waktuMode ? (n1 < n2) : (n1 > n2);
          juara3 = l0Menang ? losers[0] : losers[1];
        }
      }
    }
    
    dbg.push(`J3: ${juara3 ? juara3.nama_lengkap : "null"}`);
    
    return {
      juara1: j1,
      runnerUp: runnerUp,
      juara3: juara3,
      debugString: dbg.join("\n")
    };
    

}

// ---------------------------------------------------------------------------
// LAYAR: LOGIN / REGISTER
// ---------------------------------------------------------------------------
function LoginScreen({ apiBaseUrl, onApiBaseUrlChange, onMasuk }) {
  const [mode, setMode] = useState("login"); // login | register | otp
  const [role, setRole] = useState("operator_sekolah");
  const [nama, setNama] = useState("");
  const [instansi, setInstansi] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [otpCode, setOtpCode] = useState("");
  const [error, setError] = useState("");
  const [memuat, setMemuat] = useState(false);
  const api = useApi(apiBaseUrl, null);

  const submit = async () => {
    setError("");
    if (mode === "login") {
      if (!email.trim() || !password.trim()) return setError("Email dan kata sandi wajib diisi");
    } else if (mode === "register") {
      if (!nama.trim() || !instansi.trim() || !email.trim() || !password.trim()) {
        return setError("Semua kolom wajib diisi");
      }
    } else if (mode === "otp") {
      if (!otpCode.trim() || otpCode.length !== 6) return setError("Kode OTP harus 6 angka");
    }

    setMemuat(true);
    try {
      let body;
      if (mode === "register") {
        body = await api("/register", {
          method: "POST",
          body: JSON.stringify({ nama, instansi, email, password, role }),
        });
        // Jika sukses, masuk ke mode OTP
        setMode("otp");
        setError(""); // Clear error
        return; // Jangan login dulu
      } else if (mode === "otp") {
        body = await api("/verify-otp", {
          method: "POST",
          body: JSON.stringify({ email, code: otpCode }),
        });
      } else {
        body = await api("/login", {
          method: "POST",
          body: JSON.stringify({ email, password }),
        });
      }
      if (!body?.user || !body?.token) {
        throw new Error("Respon server tidak sesuai. Pastikan backend Go berjalan di " + apiBaseUrl);
      }
      onMasuk({ user: body.user, token: body.token });
    } catch (e) {
      if (e.code === "EMAIL_NOT_VERIFIED" || e.code === "UNVERIFIED" || e.code === "OTP_REQUIRED") {
        setMode("otp");
        setError("");
      } else {
        setError(e.message);
      }
    } finally {
      setMemuat(false);
    }
  };

  const resendOtp = async () => {
    setError("");
    setMemuat(true);
    try {
      await api("/resend-otp", {
        method: "POST",
        body: JSON.stringify({ email }),
      });
      alert("Kode OTP baru telah dikirim ke email Anda.");
    } catch (e) {
      setError(e.message);
    } finally {
      setMemuat(false);
    }
  };

  return (
    <div
      style={{
        minHeight: "100vh", display: "flex", alignItems: "center", justifyContent: "center",
        background: `linear-gradient(160deg, ${C.navyDeep} 0%, ${C.navy} 55%, #1A3157 100%)`,
        fontFamily: "'Segoe UI', system-ui, sans-serif", padding: 20,
      }}
    >
      <div style={{ display: "flex", width: "min(880px, 100%)", borderRadius: 20, overflow: "hidden", boxShadow: "0 30px 80px rgba(0,0,0,0.35)" }}>
        <div
          style={{
            flex: "0 0 42%", background: `radial-gradient(circle at 30% 20%, ${C.gold}22, transparent 60%), ${C.navyDeep}`,
            padding: "48px 36px", color: "#fff", display: "flex", flexDirection: "column", justifyContent: "space-between",
          }}
          className="hide-mobile"
        >
          <div>
            <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
              <Medal size={26} color={C.gold} />
              <span style={{ fontWeight: 700, letterSpacing: 1, fontSize: 15 }}>SEC-O2SN</span>
            </div>
            <h1 style={{ fontSize: 28, lineHeight: 1.25, marginTop: 28, fontWeight: 700 }}>
              Sistem Informasi Pendaftaran &amp; Verifikasi O2SN Provinsi
            </h1>
            <p style={{ color: "#B9C2D4", fontSize: 14.5, marginTop: 14, lineHeight: 1.6 }}>
              Satu pintu untuk pendaftaran peserta, verifikasi kelayakan, dan rekap data O2SN tingkat provinsi.
            </p>
          </div>

        </div>

        <div style={{ flex: "1", background: "#fff", padding: "48px 40px" }}>
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "baseline" }}>
            <h2 style={{ fontSize: 20, fontWeight: 700, color: C.ink, marginBottom: 4 }}>
              {mode === "otp" ? "Verifikasi Email" : mode === "login" ? "Masuk" : "Buat Akun"}
            </h2>
            {mode !== "otp" && (
              <button
                onClick={() => {
                  const newMode = mode === "login" ? "register" : "login";
                  setMode(newMode);
                  if (newMode === "register") setRole("operator_sekolah");
                  setError("");
                }}
                style={{ background: "none", border: "none", color: C.navy, fontSize: 13, cursor: "pointer", fontWeight: 600 }}
              >
                {mode === "login" ? "Belum punya akun? Daftar" : "Sudah punya akun? Masuk"}
              </button>
            )}
          </div>
          <p style={{ fontSize: 13.5, color: C.inkSoft, marginBottom: 20 }}>
            {mode === "otp" 
              ? `Kami telah mengirimkan 6 angka kode OTP ke ${email || "email Anda"}`
              : mode === "login" ? "Masukkan email dan kata sandi Anda" : "Lengkapi data untuk membuat akun baru"}
          </p>


          <form
            onSubmit={(e) => {
              e.preventDefault();
              submit();
            }}
          >
            <div style={{ display: "flex", flexDirection: "column", gap: 14 }}>
              {mode === "otp" ? (
                <Field 
                  label="Kode OTP (6 Angka)" 
                  value={otpCode} 
                  onChange={setOtpCode} 
                  type="text" 
                  placeholder="123456" 
                  maxLength={6}
                  required 
                />
              ) : (
                <>
                  {mode === "register" && (
                    <>
                      <Field label="Nama Lengkap" value={nama} onChange={setNama} placeholder="cth. Rina Kusuma" required />
                      <Field
                        label={role === "operator_sekolah" ? "Nama Sekolah" : "Instansi (Dinas Pendidikan)"}
                        value={instansi} onChange={setInstansi}
                        placeholder={role === "operator_sekolah" ? "cth. SMPN 1 Kraksaan" : "cth. Dindik Provinsi Jawa Timur"}
                        required
                      />
                    </>
                  )}
                  <Field label="Email" value={email} onChange={setEmail} type="email" placeholder="nama@instansi.go.id" required />
                  <Field label="Kata Sandi" value={password} onChange={setPassword} type="password" placeholder="••••••••" required />
                </>
              )}
            </div>

            {error && <p style={{ color: C.tidakValid, fontSize: 13, marginTop: 10 }}>{error}</p>}

            <PrimaryButton type="submit" disabled={memuat} style={{ width: "100%", justifyContent: "center", marginTop: 20, padding: "12px" }}>
              {memuat && <Loader2 size={16} className="spin" />}
              {mode === "otp" ? "Verifikasi & Masuk" : mode === "login" ? "Masuk ke Dashboard" : "Daftar & Masuk"}
            </PrimaryButton>
          </form>

          {mode === "otp" && (
            <div style={{ textAlign: "center", marginTop: 14 }}>
              <button 
                onClick={resendOtp} 
                disabled={memuat}
                style={{ background: "none", border: "none", color: C.inkSoft, fontSize: 13, cursor: "pointer", textDecoration: "underline" }}
              >
                Belum menerima email? Kirim ulang kode
              </button>
            </div>
          )}

          <p style={{ fontSize: 12, color: C.inkSoft, marginTop: 24, textAlign: "center", lineHeight: 1.6 }}>
            Gunakan email dan kata sandi resmi yang telah diberikan oleh administrator.
            <br />
            &copy; {new Date().getFullYear()} SEC-O2SN Provinsi. Seluruh hak cipta dilindungi.
          </p>
        </div>
      </div>
    </div>
  );
}

// ---------------------------------------------------------------------------
// LAYAR: DASHBOARD
// ---------------------------------------------------------------------------
function DashboardScreen({ api }) {
  const [rekap, setRekap] = useState(null);
  const [peserta, setPeserta] = useState([]);
  const [memuat, setMemuat] = useState(true);
  const [error, setError] = useState("");

  const muat = useCallback(async () => {
    setMemuat(true);
    setError("");
    try {
      const [dash, daftar] = await Promise.all([api("/dashboard/statistik"), api("/peserta")]);
      // Backend returns: { data: { valid, tidak_valid, kurang_syarat, menunggu, total_peserta } }
      const d = dash.data ?? {};
      setRekap({
        valid: d.valid ?? 0,
        tidak_valid: d.tidak_valid ?? 0,
        kurang_syarat: (d.kurang_syarat ?? 0) + (d.belum_valid ?? 0) + (d.perlu_review ?? 0),
        menunggu: d.menunggu ?? 0,
      });
      setPeserta(extractList(daftar));
    } catch (e) {
      setError(e.message);
    } finally {
      setMemuat(false);
    }
  }, [api]);

  useEffect(() => { muat(); }, [muat]);

  if (memuat) return <MuatData label="Memuat dashboard..." />;
  if (error) return <PesanError pesan={error} onCoba={muat} />;

  const chartData = [
    { name: "Valid", value: rekap.valid || 0, color: C.valid },
    { name: "Tidak Valid", value: rekap.tidak_valid || 0, color: C.tidakValid },
    { name: "Kurang Syarat", value: rekap.kurang_syarat || 0, color: C.kurang },
    { name: "Menunggu", value: rekap.menunggu || 0, color: C.menunggu },
  ];

  return (
    <div>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start" }}>
        <div>
          <h2 style={{ fontSize: 22, fontWeight: 700, color: C.ink }}>Dashboard</h2>
          <p style={{ color: C.inkSoft, fontSize: 14, marginTop: 2 }}>Rekap {peserta.length} data pendaftaran peserta O2SN</p>
        </div>
        <GhostButton onClick={muat} style={{ padding: "6px 12px" }}>Segarkan</GhostButton>
      </div>

      <div style={{ display: "grid", gridTemplateColumns: "minmax(260px, 340px) 1fr", gap: 20, marginTop: 22 }}>
        <Card style={{ padding: 20, display: "flex", flexDirection: "column", alignItems: "center" }}>
          <ResponsiveContainer width="100%" height={200}>
            <PieChart>
              <Pie data={chartData} dataKey="value" innerRadius={50} outerRadius={80} paddingAngle={2}>
                {chartData.map((d, i) => <Cell key={i} fill={d.color} />)}
              </Pie>
              <Tooltip />
            </PieChart>
          </ResponsiveContainer>
          <div style={{ display: "flex", flexWrap: "wrap", gap: 10, marginTop: 8, justifyContent: "center" }}>
            {chartData.map((d) => (
              <div key={d.name} style={{ display: "flex", alignItems: "center", gap: 6, fontSize: 12.5, color: C.inkSoft }}>
                <span style={{ width: 10, height: 10, borderRadius: 3, background: d.color, display: "inline-block" }} />
                {d.name}: {d.value}
              </div>
            ))}
          </div>
        </Card>

        <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 14, alignContent: "start" }}>
          {[
            { key: "valid", label: "Data Valid" },
            { key: "tidak_valid", label: "Data Tidak Valid" },
            { key: "kurang_syarat", label: "Kurang Memenuhi Syarat" },
            { key: "menunggu", label: "Menunggu Verifikasi" },
          ].map((s) => (
            <Card key={s.key} style={{ padding: 18 }}>
              <div style={{ fontSize: 30, fontWeight: 800, color: STATUS_META[s.key].color }}>{rekap[s.key] || 0}</div>
              <div style={{ fontSize: 13.5, color: C.inkSoft, marginTop: 4 }}>{s.label}</div>
            </Card>
          ))}
        </div>
      </div>

      <h3 style={{ fontSize: 16, fontWeight: 700, marginTop: 28, marginBottom: 12, color: C.ink }}>Rincian per Peserta</h3>
      <Card style={{ overflow: "hidden" }}>
        <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 13.5 }}>
          <thead>
            <tr style={{ background: C.paper, textAlign: "left" }}>
              {["Nama", "Sekolah", "Cabang Lomba", "Status"].map((h) => (
                <th key={h} style={{ padding: "10px 16px", color: C.inkSoft, fontWeight: 600 }}>{h}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {peserta.length === 0 ? (
              <tr>
                <td colSpan={4} style={{ padding: "32px 16px", textAlign: "center", color: C.inkSoft, fontSize: 13.5 }}>
                  Belum ada data peserta. Tambahkan peserta melalui menu Pendaftaran.
                </td>
              </tr>
            ) : (
              peserta.map((p) => {
                const cabangName = typeof p.cabang_lomba === "string" ? p.cabang_lomba : p.cabang_lomba?.nama_cabang;
                return (
                  <tr key={p._id || p.id} style={{ borderTop: `1px solid ${C.line}` }}>
                    <td style={{ padding: "12px 16px", fontWeight: 600 }}>{p.nama || p.nama_lengkap}</td>
                    <td style={{ padding: "12px 16px", color: C.inkSoft }}>{p.asal_sekolah || p.sekolah?.nama_sekolah || "-"}</td>
                    <td style={{ padding: "12px 16px", color: C.inkSoft }}>{cabangName || p.lomba?.nama_cabang || "-"}</td>
                    <td style={{ padding: "12px 16px" }}><Badge status={resolveStatus(p)} /></td>
                  </tr>
                );
              })
            )}
          </tbody>
        </table>
      </Card>
    </div>
  );
}

// ---------------------------------------------------------------------------
// LAYAR: PENDAFTARAN
// ---------------------------------------------------------------------------
function PendaftaranScreen({ api, currentUser }) {
  const [peserta, setPeserta] = useState([]);
  const [memuat, setMemuat] = useState(true);
  const [error, setError] = useState("");
  const [formTerbuka, setFormTerbuka] = useState(false);
  const [menyimpan, setMenyimpan] = useState(false);
  const [formError, setFormError] = useState("");
  const [editId, setEditId] = useState(null);

  const [nama, setNama] = useState("");
  const [nisn, setNisn] = useState("");
  const [sekolah, setSekolah] = useState(currentUser.nama_sekolah_atau_instansi || "");
  const [kabkota, setKabkota] = useState("");
  const [cabang, setCabang] = useState("");
  const [namaPelatih, setNamaPelatih] = useState("");
  const [nipPelatih, setNipPelatih] = useState("");
  const [hpPelatih, setHpPelatih] = useState("");
  const [sertifikatPelatih, setSertifikatPelatih] = useState("");
  const [namaFile, setNamaFile] = useState("");

  const [verifikasiList, setVerifikasiList] = useState([]);
  const [verifikasiIdx, setVerifikasiIdx] = useState(0);
  const [showVerifikasiPopup, setShowVerifikasiPopup] = useState(false);
  const [importSummary, setImportSummary] = useState(null);

  const [terpilih, setTerpilih] = useState([]);

  const [cabangLombaOptions, setCabangLombaOptions] = useState([]);
  const [isImporting, setIsImporting] = useState(false);
  const [uploadError, setUploadError] = useState("");
  const fileInputRef = useRef(null);
  const [pageKe, setPageKe] = useState(1);
  const [totalData, setTotalData] = useState(0);
  const [totalHalaman, setTotalHalaman] = useState(1);
  const [bukaPendaftaran, setBukaPendaftaran] = useState(true);

  const muat = useCallback(async (page = 1) => {
    setMemuat(true); setError("");
    try {
      const [resPeserta, resCabang, resPeng] = await Promise.all([
        api(`/peserta?page=${page}`),
        api("/cabang-lomba").catch(() => ({ data: [] })),
        api("/pengaturan").catch(() => ({ data: {} })),
      ]);
      setPeserta(extractList(resPeserta));
      setTotalData(resPeserta?.data?.total ?? 0);
      setTotalHalaman(resPeserta?.data?.last_page ?? 1);
      setPageKe(resPeserta?.data?.current_page ?? page);
      setCabangLombaOptions(extractList(resCabang));
      setBukaPendaftaran(resPeng?.data?.buka_pendaftaran_peserta !== false);
      
      const listCabang = extractList(resCabang);
      if (listCabang.length > 0) {
        setCabang(prev => prev || listCabang[0]._id);
      }
    } catch (e) {
      setError(e.message);
    } finally {
      setMemuat(false);
    }
  }, [api]);

  useEffect(() => { muat(pageKe); }, [muat, pageKe]);

  const handleImportFile = async (e) => {
    const file = e.target.files[0];
    if (!file) return;

    setIsImporting(true);
    setUploadError("");

    const formData = new FormData();
    formData.append("file", file);

    try {
      const res = await api("/peserta/impor", {
        method: "POST",
        body: formData,
      });
      const pesan = res?.pesan || "Data berhasil diimpor!";
      console.log("[IMPORT RESPONSE]", JSON.stringify(res, null, 2));
      const debugInfo = `auto_tidak_valid: ${res?.auto_tidak_valid ?? "?"}, perlu_verifikasi: ${res?.perlu_verifikasi ?? "?"}, menunggu: ${res?.menunggu ?? "?"}, detail: ${JSON.stringify(res?.detail_perlu_verifikasi ?? [])}`;
      if (Array.isArray(res?.gagal) && res.gagal.length > 0) {
        const detail = res.gagal.slice(0, 20).map((g) => "• " + g).join("\n");
        alert(pesan + "\n\nDetail baris gagal:\n" + detail + (res.gagal.length > 20 ? "\n… dan " + (res.gagal.length - 20) + " baris lainnya" : "") + "\n\n[DEBUG] " + debugInfo);
      } else {
        alert(pesan + "\n\n[DEBUG] " + debugInfo);
      }

      const detail = res?.detail_perlu_verifikasi || [];
      console.log("[IMPORT DETAIL]", detail);
      if (detail.length > 0) {
        setVerifikasiList(detail);
        setVerifikasiIdx(0);
        setShowVerifikasiPopup(true);
      }

      muat(pageKe);
    } catch (err) {
      setUploadError(err.message || "Gagal mengimpor data.");
    } finally {
      setIsImporting(false);
      if (fileInputRef.current) fileInputRef.current.value = "";
    }
  };

  const handleVerifikasiDecision = async (decision) => {
    const item = verifikasiList[verifikasiIdx];
    if (!item) return;
    try {
      await api(`/verifikasi/${item.peserta_id}/finalisasi`, {
        method: "POST",
        body: JSON.stringify({
          hasil_riwayat_juara: decision === "sama" ? "tidak_valid" : "valid",
          catatan: decision === "sama" ? "Otomatis: cocok dengan riwayat juara saat import" : "Otomatis: berbeda orang, lolos saat import",
        }),
      });
    } catch (_) {}

    if (verifikasiIdx < verifikasiList.length - 1) {
      setVerifikasiIdx(verifikasiIdx + 1);
    } else {
      setShowVerifikasiPopup(false);
      setVerifikasiList([]);
      muat(pageKe);
    }
  };

  const [nik, setNik] = useState("");
  const [tanggalLahir, setTanggalLahir] = useState("");
  const [jenisKelamin, setJenisKelamin] = useState("L");
  const [dokFile, setDokFile] = useState(null);

  const reset = () => {
    setNama(""); setNisn(""); setKabkota(""); setCabang("");
    setNik(""); setTanggalLahir(""); setJenisKelamin("L");
    setNamaPelatih(""); setNipPelatih(""); setHpPelatih(""); setSertifikatPelatih("");
    setNamaFile(""); setDokFile(null); setFormError(""); setFormTerbuka(false);
    setEditId(null);
  };

  const handleEdit = (p) => {
    setEditId(p._id || p.id);
    setNama(p.nama_lengkap || "");
    setNisn(p.nisn || "");
    setNik(p.nik || "");
    setTanggalLahir(p.tanggal_lahir ? p.tanggal_lahir.split("T")[0] : "");
    setJenisKelamin(p.jenis_kelamin || "L");
    setSekolah(p.asal_sekolah || p.sekolah?.nama_sekolah || "");
    setKabkota(p.sekolah?.kabupaten_kota || "");
    setCabang(typeof p.cabang_lomba === "string" ? p.cabang_lomba : (p.cabang_lomba?._id || p.cabang_lomba?.id || ""));
    setNamaPelatih(p.pelatih?.nama_lengkap || "");
    setNipPelatih(p.pelatih?.nip_nuptk || "");
    setHpPelatih(p.pelatih?.no_hp || "");
    setSertifikatPelatih(p.pelatih?.no_sertifikat || "");
    setFormTerbuka(true);
  };

  const handleDelete = async (id) => {
    if (!confirm("Yakin ingin menghapus peserta ini? Semua nilai dan dokumen terkait akan ikut terhapus.")) return;
    try {
      await api(`/peserta/${id}`, { method: "DELETE" });
      muat(pageKe);
    } catch (e) {
      alert("Gagal menghapus: " + e.message);
    }
  };

  const togglePilih = (id) => {
    setTerpilih(prev => prev.includes(id) ? prev.filter(x => x !== id) : [...prev, id]);
  };

  const pilihSemua = () => {
    setTerpilih(prev => {
      const ids = peserta.map(p => p._id || p.id);
      return prev.length === ids.length ? [] : [...new Set([...prev, ...ids])];
    });
  };

  const hapusBanyak = async () => {
    if (terpilih.length === 0) return;
    if (!confirm(`Yakin ingin menghapus ${terpilih.length} peserta terpilih? Semua data terkait akan ikut terhapus.`)) return;
    try {
      const res = await api("/peserta/hapus-banyak", {
        method: "POST",
        body: JSON.stringify({ ids: terpilih }),
      });
      alert(res?.pesan || "Berhasil menghapus.");
      setTerpilih([]);
      muat(pageKe);
    } catch (e) {
      alert("Gagal menghapus: " + e.message);
    }
  };

  const tanggalLahirValid = (() => {
    if (!tanggalLahir) return false;
    const d = new Date(tanggalLahir);
    const now = new Date();
    return d.getFullYear() >= 1900 && d < now;
  })();

  const formLengkap =
    nama.trim() && nisn.trim() && nik.trim() && tanggalLahirValid &&
    sekolah.trim() && kabkota.trim() && cabang &&
    namaPelatih.trim() && nipPelatih.trim() && hpPelatih.trim() && sertifikatPelatih.trim() &&
    (editId ? true : !!dokFile);

  const submit = async () => {
    if (!formLengkap) {
      return setFormError(editId ? "Semua kolom wajib diisi (kecuali upload dokumen) sebelum menyimpan." : "Semua kolom wajib diisi sebelum mengajukan.");
    }
    setMenyimpan(true);
    setFormError("");
    try {
      const pesertaBody = {
        cabang_lomba_id: cabang,
        nama_lengkap: nama,
        nisn: nisn,
        nik: nik,
        tanggal_lahir: tanggalLahir,
        jenis_kelamin: jenisKelamin,
        pelatih_nama_lengkap: namaPelatih || "-",
        pelatih_nip_nuptk: nipPelatih,
        pelatih_no_hp: hpPelatih || "-",
        pelatih_no_sertifikat: sertifikatPelatih,
        asal_sekolah: sekolah,
        asal_kabkota: kabkota,
      };

      const endpoint = editId ? `/peserta/${editId}` : "/peserta";
      const method = editId ? "PUT" : "POST";

      const res = await api(endpoint, {
        method,
        body: JSON.stringify(pesertaBody),
      });

      const newPesertaId = editId || (res.data?._id ?? res.data?.id);

      if (newPesertaId && dokFile) {
        const formData = new FormData();
        formData.append("jenis_dokumen", "rekomendasi_sekolah");
        formData.append("file", dokFile);
        
        await api(`/peserta/${newPesertaId}/dokumen`, {
          method: "POST",
          body: formData,
        });
      }

      reset();
      muat(pageKe);
    } catch (e) {
      setFormError(e.message);
    } finally {
      setMenyimpan(false);
    }
  };

  if (formTerbuka) {
    return (
      <div style={{ maxWidth: 640 }}>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 18 }}>
          <h2 style={{ fontSize: 20, fontWeight: 700, color: C.ink }}>{editId ? "Edit Peserta" : "Formulir Peserta Baru"}</h2>
          <button onClick={reset} style={{ background: "none", border: "none", cursor: "pointer", color: C.inkSoft }}>
            <X size={20} />
          </button>
        </div>

        <Card style={{ padding: 22, display: "flex", flexDirection: "column", gap: 16 }}>
          <div>
            <p style={{ fontSize: 12.5, fontWeight: 700, color: C.gold, letterSpacing: 0.5, marginBottom: 10 }}>DATA PESERTA</p>
            <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 12 }}>
              <Field label="Nama Peserta" value={nama} onChange={setNama} required />
              <Field label="NISN" value={nisn} onChange={setNisn} required />
              <Field label="NIK" value={nik} onChange={setNik} required />
              <label style={{ display: "flex", flexDirection: "column", gap: 6 }}>
                <span style={{ fontSize: 13, fontWeight: 600, color: C.ink }}>Tanggal Lahir *</span>
                <input type="date" value={tanggalLahir} max={new Date().toISOString().split("T")[0]} onChange={(e) => setTanggalLahir(e.target.value)} required style={{ padding: "10px 12px", borderRadius: 8, border: `1px solid ${!tanggalLahir || tanggalLahirValid ? C.line : C.tidakValid}`, background: "#fff", outline: "none", fontSize: 14 }} />
                {tanggalLahir && !tanggalLahirValid && <span style={{ fontSize: 11, color: C.tidakValid, fontWeight: 600 }}>Tanggal tidak valid (tahun harus ≥ 1900 & sebelum hari ini)</span>}
              </label>
              <label style={{ display: "flex", flexDirection: "column", gap: 6 }}>
                <span style={{ fontSize: 13, fontWeight: 600, color: C.ink }}>Jenis Kelamin *</span>
                <select value={jenisKelamin} onChange={(e) => setJenisKelamin(e.target.value)} style={{ padding: "10px 12px", borderRadius: 8, border: `1px solid ${C.line}`, background: "#fff", outline: "none" }}>
                  <option value="L">Laki-Laki</option>
                  <option value="P">Perempuan</option>
                </select>
              </label>
              <Field label="Asal Sekolah" value={sekolah} onChange={setSekolah} required />
              <Field label="Asal Kab/Kota" value={kabkota} onChange={setKabkota} placeholder="Contoh: Kota Surabaya" required />
              <label style={{ display: "flex", flexDirection: "column", gap: 6 }}>
                <span style={{ fontSize: 13, fontWeight: 600, color: C.ink }}>Cabang Lomba *</span>
                <select value={cabang} onChange={(e) => setCabang(e.target.value)} style={{ padding: "10px 12px", borderRadius: 8, border: `1px solid ${C.line}`, background: "#fff", outline: "none" }}>
                  {cabangLombaOptions.map(c => <option key={c._id} value={c._id}>{c.nama_cabang}</option>)}
                </select>
              </label>
            </div>
          </div>

          <div style={{ borderTop: `1px solid ${C.line}`, paddingTop: 16 }}>
            <p style={{ fontSize: 12.5, fontWeight: 700, color: C.gold, letterSpacing: 0.5, marginBottom: 10 }}>DATA PELATIH</p>
            <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 12 }}>
              <Field label="Nama Pelatih" value={namaPelatih} onChange={setNamaPelatih} required />
              <Field label="NIP / NUPTK" value={nipPelatih} onChange={setNipPelatih} required />
              <Field label="No. HP Pelatih" value={hpPelatih} onChange={setHpPelatih} required />
              <Field label="No. Sertifikat Pendamping" value={sertifikatPelatih} onChange={setSertifikatPelatih} required />
            </div>
          </div>

          <div style={{ borderTop: `1px solid ${C.line}`, paddingTop: 16 }}>
            <label
              style={{
                width: "100%", padding: "14px", borderRadius: 8, display: "flex", alignItems: "center",
                justifyContent: "center", gap: 8, fontSize: 14, fontWeight: 600, cursor: "pointer",
                border: `1.5px dashed ${namaFile ? C.valid : C.line}`,
                background: namaFile ? C.valid + "10" : C.paper, color: namaFile ? C.valid : C.inkSoft,
              }}
            >
              <UploadCloud size={18} />
              {namaFile ? `Terupload: ${namaFile}` : "Pilih Dokumen Persyaratan"}
              <input
                type="file"
                accept=".pdf,.jpg,.jpeg,.png"
                style={{ display: "none" }}
                onChange={(e) => {
                  const f = e.target.files?.[0];
                  if (f) {
                    setDokFile(f);
                    setNamaFile(f.name);
                  }
                }}
              />
            </label>
            <p style={{ fontSize: 11.5, color: C.inkSoft, marginTop: 6 }}>
              Unggah format PDF/JPG/PNG max 5MB. Dokumen akan diunggah langsung ke server penyimpanan.
            </p>
          </div>

          {formError && <p style={{ color: C.tidakValid, fontSize: 13 }}>{formError}</p>}

          <div style={{ display: "flex", gap: 10, justifyContent: "flex-end", alignItems: "center" }}>
            {!formLengkap && !formError && (
              <p style={{ color: C.inkSoft, fontSize: 12.5, marginRight: "auto" }}>
                {editId
                  ? "Isi semua kolom bertanda * (upload dokumen tidak wajib saat edit) untuk mengaktifkan tombol simpan."
                  : "Isi semua kolom bertanda * (termasuk upload dokumen) untuk mengaktifkan tombol ajukan."}
              </p>
            )}
            <GhostButton onClick={reset}>Batal</GhostButton>
            <PrimaryButton onClick={submit} disabled={menyimpan || !formLengkap}>
              {menyimpan && <Loader2 size={16} className="spin" />}
              {editId ? "Simpan Perubahan" : "Ajukan Pendaftaran"}
            </PrimaryButton>
          </div>
        </Card>
      </div>
    );
  }

  return (
    <div>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
        <div>
          <h2 style={{ fontSize: 22, fontWeight: 700, color: C.ink }}>Pendaftaran O2SN</h2>
          <p style={{ color: C.inkSoft, fontSize: 14, marginTop: 2 }}>Peserta yang sudah diajukan oleh sekolah Anda</p>
        </div>
        <div style={{ display: "flex", gap: 12 }}>
          <input 
            type="file" 
            ref={fileInputRef} 
            onChange={handleImportFile} 
            accept=".csv,.xlsx,.xls" 
            style={{ display: "none" }} 
          />
          <GhostButton onClick={() => fileInputRef.current?.click()} disabled={isImporting || !bukaPendaftaran}>
            {isImporting ? <Loader2 size={16} className="spin" /> : <UploadCloud size={16} />}
            Impor Excel/CSV
          </GhostButton>
          <PrimaryButton onClick={() => setFormTerbuka(true)} disabled={!bukaPendaftaran}><Plus size={16} /> Peserta Baru</PrimaryButton>
        </div>
      </div>

      {!bukaPendaftaran && (
        <div style={{ padding: "12px 16px", borderRadius: 8, background: C.tidakValid + "18", color: C.tidakValid, fontSize: 14, fontWeight: 600, marginBottom: 16, display: "flex", alignItems: "center", gap: 8 }}>
          <AlertTriangle size={16} /> Pendaftaran O2SN saat ini ditutup oleh panitia.
        </div>
      )}

      {memuat && <MuatData />}
      {error && <PesanError pesan={error} onCoba={() => muat(pageKe)} />}

      {uploadError && <Card style={{ padding: 12, background: C.tidakValid + "22", color: C.tidakValid, borderRadius: 8, marginBottom: 16, fontSize: 14, whiteSpace: "pre-wrap" }}>{uploadError}</Card>}

      {!memuat && !error && peserta.length > 0 && (
        <div style={{ display: "flex", alignItems: "center", gap: 12, marginTop: 20, marginBottom: 8 }}>
          <label style={{ display: "flex", alignItems: "center", gap: 6, fontSize: 13, color: C.inkSoft, cursor: "pointer" }}>
            <input
              type="checkbox"
              checked={peserta.length > 0 && terpilih.length === peserta.length}
              onChange={pilihSemua}
              style={{ width: 16, height: 16, accentColor: C.navy }}
            />
            Pilih Semua ({terpilih.length}/{peserta.length})
          </label>
          {terpilih.length > 0 && (
            <button
              onClick={hapusBanyak}
              style={{
                display: "inline-flex", alignItems: "center", gap: 6,
                background: C.tidakValid, color: "#fff", border: "none", borderRadius: 8,
                padding: "7px 14px", fontSize: 13, fontWeight: 600, cursor: "pointer",
              }}
            >
              <Trash2 size={14} /> Hapus {terpilih.length} Terpilih
            </button>
          )}
        </div>
      )}

      {!memuat && !error && (
        <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(280px, 1fr))", gap: 14, marginTop: 20 }}>
          {peserta.map((p) => (
            <Card key={p._id || p.id} style={{ padding: 16, position: "relative", border: terpilih.includes(p._id || p.id) ? `2px solid ${C.navy}` : undefined }}>
              <div style={{ display: "flex", alignItems: "flex-start", gap: 8 }}>
                <input
                  type="checkbox"
                  checked={terpilih.includes(p._id || p.id)}
                  onChange={() => togglePilih(p._id || p.id)}
                  style={{ width: 16, height: 16, accentColor: C.navy, marginTop: 2, flexShrink: 0 }}
                />
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div style={{ fontWeight: 700, color: C.ink }}>{p.nama || p.nama_lengkap}</div>
              <div style={{ fontSize: 13, color: C.inkSoft, marginTop: 4 }}>NISN: {p.nisn}</div>
              <div style={{ fontSize: 13, color: C.inkSoft }}>NIK: {p.nik || "-"}</div>
              <div style={{ fontSize: 13, color: C.inkSoft }}>
                {p.asal_sekolah || p.sekolah?.nama_sekolah || "-"} • {p.cabang_lomba?.nama_cabang || p.cabang_lomba || "-"}
              </div>
              <div style={{ fontSize: 13, color: C.inkSoft }}>
                Kab/Kota: {p.sekolah?.kabupaten_kota || p.asal_kabkota || "-"}
              </div>
              <div style={{ fontSize: 13, color: C.inkSoft, marginTop: 4 }}>
                Pelatih: {p.pelatih?.nama || p.pelatih?.nama_lengkap || "(belum diisi)"}
              </div>
              <div style={{ fontSize: 13, color: C.inkSoft }}>
                NIP/NUPTK: {p.pelatih?.nip_nuptk || "-"} • No. Sertifikat: {p.pelatih?.no_sertifikat || "-"}
              </div>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginTop: 10 }}>
                <Badge status={resolveStatus(p)} />
                <div style={{ display: "flex", gap: 6 }}>
                  <button
                    onClick={() => handleEdit(p)}
                    title="Edit"
                    style={{
                      background: C.navy + "15", border: "none", borderRadius: 6,
                      padding: "6px 8px", cursor: "pointer", color: C.navy,
                      display: "flex", alignItems: "center", gap: 4, fontSize: 12, fontWeight: 600,
                    }}
                  >
                    <Pencil size={14} /> Edit
                  </button>
                  <button
                    onClick={() => handleDelete(p._id || p.id)}
                    title="Hapus"
                    style={{
                      background: C.tidakValid + "15", border: "none", borderRadius: 6,
                      padding: "6px 8px", cursor: "pointer", color: C.tidakValid,
                      display: "flex", alignItems: "center", gap: 4, fontSize: 12, fontWeight: 600,
                    }}
                  >
                    <Trash2 size={14} /> Hapus
                  </button>
                </div>
              </div>
                </div>
              </div>
            </Card>
          ))}
          {peserta.length === 0 && (
            <p style={{ color: C.inkSoft, fontSize: 14 }}>Belum ada peserta yang diajukan.</p>
          )}
        </div>
      )}

      {!memuat && !error && totalData > 0 && (
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginTop: 16, flexWrap: "wrap", gap: 12 }}>
          <div style={{ fontSize: 13, color: C.inkSoft }}>
            Menampilkan {peserta.length} dari {totalData} data · Halaman {pageKe} dari {totalHalaman}
          </div>
          <div style={{ display: "flex", gap: 8 }}>
            <button
              onClick={() => setPageKe(pageKe - 1)}
              disabled={pageKe <= 1}
              style={{
                display: "inline-flex", alignItems: "center", gap: 6,
                background: pageKe <= 1 ? C.paper : "#fff", color: pageKe <= 1 ? C.inkSoft : C.navy,
                border: `1px solid ${C.line}`, borderRadius: 8, padding: "8px 14px", fontSize: 13, fontWeight: 600, cursor: pageKe <= 1 ? "not-allowed" : "pointer",
              }}
            >
              <ChevronLeft size={15} /> Sebelumnya
            </button>
            <button
              onClick={() => setPageKe(pageKe + 1)}
              disabled={pageKe >= totalHalaman}
              style={{
                display: "inline-flex", alignItems: "center", gap: 6,
                background: pageKe >= totalHalaman ? C.paper : "#fff", color: pageKe >= totalHalaman ? C.inkSoft : C.navy,
                border: `1px solid ${C.line}`, borderRadius: 8, padding: "8px 14px", fontSize: 13, fontWeight: 600, cursor: pageKe >= totalHalaman ? "not-allowed" : "pointer",
              }}
            >
              Berikutnya <ChevronRight size={15} />
            </button>
          </div>
        </div>
      )}

      {showVerifikasiPopup && verifikasiList.length > 0 && (
        <div style={{ position: "fixed", inset: 0, background: "rgba(0,0,0,0.5)", display: "flex", alignItems: "center", justifyContent: "center", zIndex: 9999 }}>
          <div style={{ background: "#fff", borderRadius: 12, padding: 28, maxWidth: 520, width: "90%", maxHeight: "80vh", overflow: "auto", boxShadow: "0 8px 32px rgba(0,0,0,0.18)" }}>
            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 16 }}>
              <h3 style={{ fontSize: 18, fontWeight: 700, color: C.navyDeep, margin: 0 }}>Verifikasi Otomatis ({verifikasiIdx + 1}/{verifikasiList.length})</h3>
              <button onClick={() => { setShowVerifikasiPopup(false); setVerifikasiList([]); muat(pageKe); }} style={{ background: "none", border: "none", cursor: "pointer", color: C.inkSoft }}>
                <X size={20} />
              </button>
            </div>

            {(() => {
              const item = verifikasiList[verifikasiIdx];
              if (!item) return null;
              return (
                <div>
                  <div style={{ background: C.paper, borderRadius: 8, padding: 16, marginBottom: 16 }}>
                    <div style={{ fontSize: 13, color: C.inkSoft, marginBottom: 4 }}>Data Peserta Baru</div>
                    <div style={{ fontSize: 16, fontWeight: 700, color: C.ink }}>{item.nama}</div>
                    <div style={{ fontSize: 13, color: C.inkSoft, marginTop: 4 }}>NISN: {item.nisn || "-"}</div>
                    <div style={{ fontSize: 13, color: C.inkSoft }}>Alasan: {item.alasan}</div>
                  </div>

                  {item.kandidat && item.kandidat.length > 0 && (
                    <div style={{ marginBottom: 16 }}>
                      <div style={{ fontSize: 13, fontWeight: 600, color: C.ink, marginBottom: 8 }}>Kandidat dari Riwayat Juara:</div>
                      {item.kandidat.map((k, i) => (
                        <div key={i} style={{ background: "#FFF7ED", border: `1px solid ${C.gold}`, borderRadius: 8, padding: 12, marginBottom: 8 }}>
                          <div style={{ fontSize: 14, fontWeight: 600, color: C.ink }}>{k.nama} {k.nisn ? `(NISN: ${k.nisn})` : ""}</div>
                          <div style={{ fontSize: 13, color: C.inkSoft, marginTop: 2 }}>{k.cabang} — {k.tahun} — {k.peringkat || "-"}</div>
                        </div>
                      ))}
                    </div>
                  )}

                  <div style={{ display: "flex", gap: 12 }}>
                    <button
                      onClick={() => handleVerifikasiDecision("beda")}
                      style={{ flex: 1, padding: "10px 16px", borderRadius: 8, border: `1px solid ${C.valid}`, background: "#fff", color: C.valid, fontWeight: 600, fontSize: 14, cursor: "pointer" }}
                    >
                      Beda Orang (Lolos)
                    </button>
                    <button
                      onClick={() => handleVerifikasiDecision("sama")}
                      style={{ flex: 1, padding: "10px 16px", borderRadius: 8, border: "none", background: C.tidakValid, color: "#fff", fontWeight: 600, fontSize: 14, cursor: "pointer" }}
                    >
                      Orang yang Sama (Tolak)
                    </button>
                  </div>
                </div>
              );
            })()}
          </div>
        </div>
      )}
    </div>
  );
}
// ---------------------------------------------------------------------------
function VerifikasiScreen({ api }) {
  const [peserta, setPeserta] = useState([]);
  const [memuat, setMemuat] = useState(true);
  const [error, setError] = useState("");
  const [dialog, setDialog] = useState(null);
  const [memverifikasiId, setMemverifikasiId] = useState(null);
  const [reviewData, setReviewData] = useState(null);
  const [pageKe, setPageKe] = useState(1);
  const [totalData, setTotalData] = useState(0);
  const [totalHalaman, setTotalHalaman] = useState(1);
  const [filterStatus, setFilterStatus] = useState("semua");

  const muat = useCallback(async (page = 1) => {
    setMemuat(true); setError("");
    try {
      let url = `/peserta?page=${page}`;
      if (filterStatus && filterStatus !== "semua") {
        url += `&status_verifikasi=${filterStatus}`;
      }
      const res = await api(url);
      setPeserta(extractList(res));
      setTotalData(res?.data?.total ?? 0);
      setTotalHalaman(res?.data?.last_page ?? 1);
      setPageKe(res?.data?.current_page ?? page);
    } catch (e) {
      setError(e.message);
    } finally {
      setMemuat(false);
    }
  }, [api, filterStatus]);

  useEffect(() => { muat(pageKe); }, [muat, pageKe]);

  const lanjutkanFinalisasi = async (p, id, hasilVerifikasi, catatanCek) => {
    try {
      const finRes = await api(`/verifikasi/${id}/finalisasi`, {
        method: "POST",
        body: JSON.stringify({
          hasil_riwayat_juara: hasilVerifikasi,
          catatan: catatanCek
        })
      });
      
      const statusAkhir = finRes?.data?.status_akhir || finRes?.status_akhir || hasilVerifikasi;
      
      setPeserta((prev) => prev.map((x) => ((x._id || x.id) === id ? { ...x, status_verifikasi: statusAkhir, status: statusAkhir } : x)));
      setDialog({ nama: p.nama_lengkap || p.nama, status: statusAkhir, catatan: catatanCek });
    } catch (e) {
      setDialog({ nama: p.nama_lengkap || p.nama, status: "tidak_valid", catatan: e.message, error: true });
    } finally {
      setMemverifikasiId(null);
      setReviewData(null);
    }
  };

  const jalankan = async (p) => {
    const id = p._id || p.id;
    setMemverifikasiId(id);
    try {
      // 1. Cek Riwayat
      const dateStr = p.tanggal_lahir ? p.tanggal_lahir.substring(0, 10) : "";
      const cabangStr = typeof p.cabang_lomba === "string" ? p.cabang_lomba : p.cabang_lomba?.nama_cabang || "";
      const cekRes = await api(`/verifikasi/cek-riwayat-juara`, { 
        method: "POST", 
        body: JSON.stringify({ 
          nisn: p.nisn,
          nama_lengkap: p.nama_lengkap || p.nama,
          tanggal_lahir: dateStr,
          cabang_lomba: cabangStr
        }) 
      });
      
      const hasilVerifikasiRaw = (cekRes?.data?.hasil_verifikasi || cekRes?.hasil_verifikasi || "VALID").toUpperCase();
      const catatanCek = cekRes?.data?.pesan || cekRes?.pesan || "Pengecekan riwayat juara selesai.";
      const detailRiwayat = cekRes?.data?.detail_riwayat || cekRes?.detail_riwayat || null;
      const kandidat = cekRes?.data?.kandidat || cekRes?.kandidat || [];
      
      if (hasilVerifikasiRaw === "PERLU_VERIFIKASI" || hasilVerifikasiRaw === "PERLU_REVIEW_MANUAL") {
        setReviewData({ p, id, catatanCek, kandidat, detailRiwayat });
        return; // Jeda di sini, tunggu input pengguna
      }

      // Backend finalisasi menerima: valid | tidak_valid | perlu_verifikasi | kurang_syarat
      const mapHasil = { "VALID": "valid", "TIDAK_VALID": "tidak_valid" };
      const hasilVerifikasi = mapHasil[hasilVerifikasiRaw] || "valid";
      
      let catatanFinal = catatanCek;
      if (hasilVerifikasi === "tidak_valid" && detailRiwayat) {
        catatanFinal = `${catatanCek} Detail: ${detailRiwayat.tingkat} ${detailRiwayat.tahun}, ${detailRiwayat.cabang_lomba} (${detailRiwayat.peringkat})`;
      }

      await lanjutkanFinalisasi(p, id, hasilVerifikasi, catatanFinal);
    } catch (e) {
      setDialog({ nama: p.nama_lengkap || p.nama, status: "tidak_valid", catatan: e.message, error: true });
      setMemverifikasiId(null);
    }
  };

  if (memuat) return <MuatData label="Memuat data peserta..." />;
  if (error) return <PesanError pesan={error} onCoba={() => muat(pageKe)} />;

  return (
    <div>
      <h2 style={{ fontSize: 22, fontWeight: 700, color: C.ink }}>Verifikasi Data</h2>
      <p style={{ color: C.inkSoft, fontSize: 14, marginTop: 2 }}>
        Cek riwayat prestasi O2SN nasional/internasional &amp; kelengkapan data pelatih
      </p>

      <div style={{ display: "flex", alignItems: "center", gap: 12, marginTop: 16 }}>
        <label style={{ fontSize: 13, fontWeight: 600, color: C.ink }}>Filter Status:</label>
        <select
          value={filterStatus}
          onChange={(e) => { setFilterStatus(e.target.value); setPageKe(1); }}
          style={{
            padding: "8px 12px", borderRadius: 8, border: `1px solid ${C.line}`,
            fontSize: 13, fontWeight: 600, color: C.ink, background: "#fff", cursor: "pointer",
          }}
        >
          <option value="semua">Semua</option>
          <option value="menunggu">Menunggu</option>
          <option value="valid">Valid</option>
          <option value="tidak_valid">Tidak Valid</option>
        </select>
      </div>

      <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(320px, 1fr))", gap: 14, marginTop: 14 }}>
        {peserta.map((p) => (
          <Card key={p._id || p.id} style={{ padding: 16 }}>
            <div style={{ fontWeight: 700, color: C.ink }}>{p.nama || p.nama_lengkap}</div>
            <div style={{ fontSize: 13, color: C.inkSoft, marginTop: 4 }}>
              {p.asal_sekolah || p.sekolah?.nama_sekolah || "-"} • {p.cabang_lomba?.nama_cabang || p.cabang_lomba || "-"}
            </div>
            <div style={{ fontSize: 13, color: C.inkSoft }}>
              NIK: {p.nik || "-"} • Kab/Kota: {p.sekolah?.kabupaten_kota || p.asal_kabkota || "-"}
            </div>
            <div style={{ fontSize: 13, color: C.inkSoft }}>
              Pelatih: {p.pelatih?.nama || p.pelatih?.nama_lengkap || "(belum diisi)"} {p.pelatih?.nip_nuptk ? `(${p.pelatih.nip_nuptk})` : ""}
            </div>
            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginTop: 12 }}>
              <Badge status={resolveStatus(p)} />
              <GhostButton 
                onClick={() => jalankan(p)} 
                style={{ padding: "6px 14px" }} 
                disabled={(() => { const st = resolveStatus(p); return st === "valid" || st === "tidak_valid"; })()}
              >
                {memverifikasiId === p._id ? <Loader2 size={15} className="spin" /> : <ShieldCheck size={15} />}
                Verifikasi
              </GhostButton>
            </div>
          </Card>
        ))}
      </div>

      {peserta.length === 0 && (
        <p style={{ color: C.inkSoft, fontSize: 14, marginTop: 20 }}>Tidak ada data peserta untuk diverifikasi.</p>
      )}

      {!memuat && !error && totalData > 0 && (
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginTop: 16, flexWrap: "wrap", gap: 12 }}>
          <div style={{ fontSize: 13, color: C.inkSoft }}>
            Menampilkan {peserta.length} dari {totalData} data · Halaman {pageKe} dari {totalHalaman}
          </div>
          <div style={{ display: "flex", gap: 8 }}>
            <button
              onClick={() => setPageKe(pageKe - 1)}
              disabled={pageKe <= 1}
              style={{
                display: "inline-flex", alignItems: "center", gap: 6,
                background: pageKe <= 1 ? C.paper : "#fff", color: pageKe <= 1 ? C.inkSoft : C.navy,
                border: `1px solid ${C.line}`, borderRadius: 8, padding: "8px 14px", fontSize: 13, fontWeight: 600, cursor: pageKe <= 1 ? "not-allowed" : "pointer",
              }}
            >
              <ChevronLeft size={15} /> Sebelumnya
            </button>
            <button
              onClick={() => setPageKe(pageKe + 1)}
              disabled={pageKe >= totalHalaman}
              style={{
                display: "inline-flex", alignItems: "center", gap: 6,
                background: pageKe >= totalHalaman ? C.paper : "#fff", color: pageKe >= totalHalaman ? C.inkSoft : C.navy,
                border: `1px solid ${C.line}`, borderRadius: 8, padding: "8px 14px", fontSize: 13, fontWeight: 600, cursor: pageKe >= totalHalaman ? "not-allowed" : "pointer",
              }}
            >
              Berikutnya <ChevronRight size={15} />
            </button>
          </div>
        </div>
      )}

      {dialog && (
        <div
          style={{ position: "fixed", inset: 0, background: "rgba(11,24,48,0.55)", display: "flex", alignItems: "center", justifyContent: "center", zIndex: 50 }}
          onClick={() => setDialog(null)}
        >
          <div onClick={(e) => e.stopPropagation()} style={{ background: "#fff", borderRadius: 14, padding: 26, width: 400, maxWidth: "90vw" }}>
            <p style={{ fontSize: 12.5, color: C.inkSoft, fontWeight: 600 }}>
              {dialog.error ? "GAGAL MEMVERIFIKASI" : "HASIL VERIFIKASI"}
            </p>
            <h3 style={{ fontSize: 18, fontWeight: 700, marginTop: 4, color: C.ink }}>{dialog.nama}</h3>
            <p style={{ fontSize: 14, color: C.ink, marginTop: 12, lineHeight: 1.5 }}>{dialog.catatan}</p>
            {!dialog.error && <div style={{ marginTop: 14 }}><Badge status={dialog.status} /></div>}
            <PrimaryButton onClick={() => setDialog(null)} style={{ width: "100%", justifyContent: "center", marginTop: 20 }}>Tutup</PrimaryButton>
          </div>
        </div>
      )}

      {reviewData && (
        <div
          style={{ position: "fixed", inset: 0, background: "rgba(11,24,48,0.5)", display: "flex", alignItems: "center", justifyContent: "center", zIndex: 50 }}
        >
          <div style={{ background: "#fff", borderRadius: 14, padding: 24, width: 500, maxWidth: "90vw", maxHeight: "90vh", overflowY: "auto" }}>
            <div style={{ display: "flex", alignItems: "center", gap: 10, color: C.kurang, marginBottom: 16 }}>
              <AlertTriangle size={28} />
              <h3 style={{ fontSize: 18, fontWeight: 700, margin: 0 }}>Perlu Verifikasi Manual</h3>
            </div>
            
            <p style={{ fontSize: 14, color: C.ink, marginBottom: 20 }}>
              {reviewData.detailRiwayat 
                ? "Sistem menemukan kecocokan data peserta ini di database mantan juara nasional/internasional. Mohon verifikasi kembali:"
                : "Sistem menemukan nama yang mirip di database mantan juara, tapi tanggal lahirnya berbeda. Mohon teliti data di bawah ini:"}
            </p>

            <div style={{ background: "#f8fafc", padding: 16, borderRadius: 8, marginBottom: 20 }}>
              <div style={{ fontSize: 12, fontWeight: 700, color: C.inkSoft, textTransform: "uppercase", marginBottom: 8 }}>Data Pendaftar (Saat ini)</div>
              <div style={{ fontWeight: 600 }}>{reviewData.p.nama_lengkap || reviewData.p.nama}</div>
              <div style={{ fontSize: 14, color: C.inkSoft }}>
                Tgl Lahir: {reviewData.p.tanggal_lahir ? new Date(reviewData.p.tanggal_lahir).toLocaleDateString('id-ID') : '-'} <br/>
                Cabang: {reviewData.p.cabang_lomba?.nama_cabang || reviewData.p.cabang_lomba || '-'} <br/>
                Sekolah: {reviewData.p.asal_sekolah || reviewData.p.sekolah?.nama_sekolah || '-'}
              </div>
            </div>

            <div style={{ fontSize: 12, fontWeight: 700, color: C.inkSoft, textTransform: "uppercase", marginBottom: 8 }}>Kandidat Mantan Juara di Database</div>
            <div style={{ display: "flex", flexDirection: "column", gap: 10, marginBottom: 24 }}>
              {reviewData.detailRiwayat ? (
                <div style={{ border: `1px solid ${C.line}`, padding: 12, borderRadius: 8, background: "#fff5f5" }}>
                  <div style={{ fontWeight: 600, color: C.tidakValid }}>Kecocokan Identitas Ditemukan!</div>
                  <div style={{ fontSize: 13, color: C.ink, marginTop: 4 }}>
                    Tingkat: <strong>{reviewData.detailRiwayat.tingkat}</strong> <br/>
                    Cabang: {reviewData.detailRiwayat.cabang_lomba} ({reviewData.detailRiwayat.tahun}) <br/>
                    Peringkat: {reviewData.detailRiwayat.peringkat} <br/>
                    Sumber: {reviewData.detailRiwayat.sumber_data}
                  </div>
                </div>
              ) : reviewData.kandidat.map((k, i) => (
                <div key={i} style={{ border: `1px solid ${C.line}`, padding: 12, borderRadius: 8 }}>
                  <div style={{ fontWeight: 600 }}>{k.nama_lengkap}</div>
                  <div style={{ fontSize: 13, color: C.inkSoft }}>
                    Tgl Lahir: {k.tanggal_lahir ? new Date(k.tanggal_lahir).toLocaleDateString('id-ID') : '-'} <br/>
                    Cabang: {k.cabang_lomba} ({k.tahun_juara})
                  </div>
                </div>
              ))}
              {!reviewData.detailRiwayat && reviewData.kandidat.length === 0 && <p style={{ fontSize: 13, color: C.inkSoft }}>Detail kandidat tidak tersedia.</p>}
            </div>

            <div style={{ fontSize: 14, fontWeight: 600, marginBottom: 12, textAlign: "center" }}>Apakah ini orang yang sama?</div>
            <div style={{ display: "flex", gap: 12 }}>
              <GhostButton 
                style={{ flex: 1, borderColor: C.valid, color: C.valid }}
                onClick={() => lanjutkanFinalisasi(reviewData.p, reviewData.id, "valid", "Lolos verifikasi manual. Pendaftar ini dipastikan berbeda dengan data mantan juara.")}
              >
                Beda Orang (Lolos)
              </GhostButton>
              <PrimaryButton 
                style={{ flex: 1, background: C.tidakValid, border: `1px solid ${C.tidakValid}` }}
                onClick={() => lanjutkanFinalisasi(reviewData.p, reviewData.id, "tidak_valid", "Gagal verifikasi manual. Pendaftar ini diidentifikasi sebagai orang yang sama dengan mantan juara.")}
              >
                Orang yg Sama (Tolak)
              </PrimaryButton>
            </div>
            
            <div style={{ textAlign: "center", marginTop: 16 }}>
              <button 
                onClick={() => { setReviewData(null); setMemverifikasiId(null); }} 
                style={{ background: "none", border: "none", color: C.inkSoft, fontSize: 13, cursor: "pointer", textDecoration: "underline" }}
              >
                Batal Verifikasi
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

// ---------------------------------------------------------------------------
// DUMMY SCREENS FOR SIDEBAR COMPLETENESS
// ---------------------------------------------------------------------------
// ---------------------------------------------------------------------------
// LAYAR: RIWAYAT PRESTASI (ADMIN)
// ---------------------------------------------------------------------------
function RiwayatPrestasiScreen({ api }) {
  const [data, setData] = useState([]);
  const [memuat, setMemuat] = useState(true);
  const [error, setError] = useState(null);
  const [search, setSearch] = useState("");
  const [pageKe, setPageKe] = useState(1);
  const [totalData, setTotalData] = useState(0);
  const [totalHalaman, setTotalHalaman] = useState(1);
  
  // States for uploading
  const [isUploading, setIsUploading] = useState(false);
  const [uploadError, setUploadError] = useState("");
  const fileInputRef = React.useRef(null);
  const [terpilih, setTerpilih] = useState([]);

  const muat = useCallback(async (query = "", page = 1) => {
    setMemuat(true); setError(null);
    try {
      const res = await api(`/admin/riwayat-juara?search=${encodeURIComponent(query)}&page=${page}&per_page=10`);
      setData(extractList(res));
      setTotalData(res?.data?.total ?? 0);
      setTotalHalaman(res?.data?.last_page ?? 1);
      setPageKe(res?.data?.current_page ?? page);
    } catch (e) {
      setError(e.message);
    } finally {
      setMemuat(false);
    }
  }, [api]);

  useEffect(() => { muat(search, pageKe); }, [muat, pageKe]);

  const handleSearch = (e) => {
    e.preventDefault();
    if (pageKe !== 1) { setPageKe(1); return; }
    muat(search, 1);
  };

  const hapus = async (r) => {
    if (!window.confirm(`Hapus data riwayat prestasi atas nama ${r.nama_lengkap}?`)) return;
    setUploadError("");
    try {
      await api(`/admin/riwayat-juara/${r._id}`, { method: "DELETE" });
      if (data.length === 1 && pageKe > 1) {
        setPageKe(pageKe - 1); // useEffect akan memuat ulang halaman sebelumnya
      } else {
        muat(search, pageKe);
      }
    } catch (err) {
      setUploadError(err.message || "Gagal menghapus data.");
    }
  };

  const togglePilih = (id) => {
    setTerpilih(prev => prev.includes(id) ? prev.filter(x => x !== id) : [...prev, id]);
  };

  const pilihSemua = () => {
    setTerpilih(prev => prev.length === data.length ? [] : [...new Set([...prev, ...data.map(r => r._id)])]);
  };

  const hapusBanyak = async () => {
    if (terpilih.length === 0) return;
    if (!window.confirm(`Hapus ${terpilih.length} data riwayat prestasi terpilih?`)) return;
    setUploadError("");
    try {
      await api("/admin/riwayat-juara/hapus-banyak", {
        method: "POST",
        body: JSON.stringify({ ids: terpilih }),
      });
      setTerpilih([]);
      if (data.length === terpilih.length && pageKe > 1) {
        setPageKe(pageKe - 1); // useEffect akan memuat ulang halaman sebelumnya
      } else {
        muat(search, pageKe);
      }
    } catch (err) {
      setUploadError(err.message || "Gagal menghapus data.");
    }
  };

  const handleFileChange = async (e) => {
    const file = e.target.files[0];
    if (!file) return;

    setIsUploading(true);
    setUploadError("");
    
    const formData = new FormData();
    formData.append("file", file);

    try {
      const res = await api("/admin/riwayat-juara/impor", {
        method: "POST",
        body: formData, // the useApi wrapper should handle FormData without setting content-type
      });
      const pesan = res?.pesan || "Data berhasil diimpor!";
      if (pesan.includes("0 data")) {
        alert("GAGAL: " + pesan + "\nPeriksa format file (header harus: nisn | nama_lengkap | tanggal_lahir | tingkat | tahun | cabang_lomba | peringkat | sumber_data)");
      } else {
        alert(pesan);
      }
      if (pageKe !== 1) {
        setPageKe(1); // data terbaru tampil di halaman pertama
      } else {
        muat(search, 1);
      }
    } catch (err) {
      setUploadError(err.message || "Gagal mengimpor data.");
    } finally {
      setIsUploading(false);
      if (fileInputRef.current) fileInputRef.current.value = "";
    }
  };

  return (
    <div>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", marginBottom: 20 }}>
        <div>
          <h2 style={{ fontSize: 24, fontWeight: 700, color: C.navyDeep }}>Data Riwayat Prestasi (Mantan Juara)</h2>
          <p style={{ color: C.inkSoft, fontSize: 14, marginTop: 4 }}>
            Data referensi silang (blacklist) untuk mendeteksi atlet yang mendaftar kembali di tingkat yang sama.
          </p>
        </div>
        
        <div style={{ display: "flex", gap: 12 }}>
          <input 
            type="file" 
            ref={fileInputRef} 
            onChange={handleFileChange} 
            accept=".csv,.xlsx,.xls" 
            style={{ display: "none" }} 
          />
          <PrimaryButton onClick={() => fileInputRef.current?.click()} disabled={isUploading} style={{ background: C.navy }}>
            {isUploading ? <Loader2 size={16} className="spin" /> : <UploadCloud size={16} />}
            Impor Excel/CSV
          </PrimaryButton>
        </div>
      </div>

      <Card style={{ padding: 24, marginBottom: 24 }}>
        <form onSubmit={handleSearch} style={{ display: "flex", gap: 12, marginBottom: 24 }}>
          <input 
            type="text" 
            placeholder="Cari nama peserta..." 
            value={search} 
            onChange={(e) => setSearch(e.target.value)} 
            style={{ flex: 1, padding: "10px 14px", borderRadius: 8, border: `1px solid ${C.line}` }} 
          />
          <PrimaryButton type="submit" style={{ padding: "10px 20px" }}>Cari</PrimaryButton>
        </form>

        {uploadError && <div style={{ padding: 12, background: C.tidakValid + "22", color: C.tidakValid, borderRadius: 8, marginBottom: 16, fontSize: 14 }}>{uploadError}</div>}

        {!memuat && !error && terpilih.length > 0 && (
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 12, padding: "10px 14px", background: C.tidakValid + "11", border: `1px solid ${C.tidakValid}44`, borderRadius: 8 }}>
            <div style={{ fontSize: 13, color: C.ink, fontWeight: 600 }}>{terpilih.length} data dipilih</div>
            <button
              onClick={hapusBanyak}
              style={{
                display: "inline-flex", alignItems: "center", gap: 6,
                background: C.tidakValid, color: "#fff", border: "none",
                borderRadius: 8, padding: "8px 14px", fontSize: 13, fontWeight: 700, cursor: "pointer",
              }}
            >
              <Trash2 size={14} /> Hapus Terpilih ({terpilih.length})
            </button>
          </div>
        )}

        {memuat ? (
          <MuatData label="Memuat riwayat prestasi..." />
        ) : error ? (
          <PesanError pesan={error} onCoba={() => muat(search)} />
        ) : (
          <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 14 }}>
            <thead>
              <tr style={{ background: C.paper, textAlign: "left" }}>
                <th style={{ padding: "12px 16px", width: 40 }}>
                  <input type="checkbox" checked={data.length > 0 && terpilih.length === data.length} onChange={pilihSemua} title="Pilih semua di halaman ini" />
                </th>
                <th style={{ padding: "12px 16px", color: C.inkSoft, fontWeight: 600 }}>Nama Lengkap</th>
                <th style={{ padding: "12px 16px", color: C.inkSoft, fontWeight: 600 }}>NISN</th>
                <th style={{ padding: "12px 16px", color: C.inkSoft, fontWeight: 600 }}>Cabang Olahraga</th>
                <th style={{ padding: "12px 16px", color: C.inkSoft, fontWeight: 600 }}>Tahun / Tingkat</th>
                <th style={{ padding: "12px 16px", color: C.inkSoft, fontWeight: 600 }}>Peringkat</th>
                <th style={{ padding: "12px 16px", color: C.inkSoft, fontWeight: 600 }}>Aksi</th>
              </tr>
            </thead>
            <tbody>
              {data.map((r, i) => (
                <tr key={r._id || i} style={{ borderBottom: `1px solid ${C.line}` }}>
                  <td style={{ padding: "12px 16px" }}>
                    <input type="checkbox" checked={terpilih.includes(r._id)} onChange={() => togglePilih(r._id)} />
                  </td>
                  <td style={{ padding: "12px 16px", fontWeight: 600 }}>{r.nama_lengkap}</td>
                  <td style={{ padding: "12px 16px", color: C.inkSoft }}>{r.nisn || "-"}</td>
                  <td style={{ padding: "12px 16px", color: C.inkSoft }}>{r.cabang_lomba}</td>
                  <td style={{ padding: "12px 16px", color: C.inkSoft }}>{r.tahun} - {r.tingkat}</td>
                  <td style={{ padding: "12px 16px", fontWeight: 600 }}>{r.peringkat || "-"}</td>
                  <td style={{ padding: "12px 16px" }}>
                    <button
                      onClick={() => hapus(r)}
                      title="Hapus data"
                      style={{
                        display: "inline-flex", alignItems: "center", gap: 6,
                        background: "transparent", border: `1px solid ${C.tidakValid}44`, color: C.tidakValid,
                        borderRadius: 6, padding: "5px 10px", fontSize: 12.5, fontWeight: 600, cursor: "pointer",
                      }}
                    >
                      <Trash2 size={13} /> Hapus
                    </button>
                  </td>
                </tr>
              ))}
              {data.length === 0 && (
                <tr>
                  <td colSpan={7} style={{ padding: "32px 16px", textAlign: "center", color: C.inkSoft }}>
                    Belum ada data referensi juara. Silakan impor dari format Excel/CSV.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        )}

        {!memuat && !error && totalData > 0 && (
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginTop: 16, flexWrap: "wrap", gap: 12 }}>
            <div style={{ fontSize: 13, color: C.inkSoft }}>
              Menampilkan {data.length} dari {totalData} data · Halaman {pageKe} dari {totalHalaman}
            </div>
            <div style={{ display: "flex", gap: 8 }}>
              <button
                onClick={() => setPageKe(pageKe - 1)}
                disabled={pageKe <= 1}
                style={{
                  display: "inline-flex", alignItems: "center", gap: 6,
                  background: pageKe <= 1 ? C.paper : "#fff", color: pageKe <= 1 ? C.inkSoft : C.navy,
                  border: `1px solid ${C.line}`, borderRadius: 8, padding: "8px 14px", fontSize: 13, fontWeight: 600, cursor: pageKe <= 1 ? "not-allowed" : "pointer",
                }}
              >
                <ChevronLeft size={15} /> Sebelumnya
              </button>
              <button
                onClick={() => setPageKe(pageKe + 1)}
                disabled={pageKe >= totalHalaman}
                style={{
                  display: "inline-flex", alignItems: "center", gap: 6,
                  background: pageKe >= totalHalaman ? C.paper : "#fff", color: pageKe >= totalHalaman ? C.inkSoft : C.navy,
                  border: `1px solid ${C.line}`, borderRadius: 8, padding: "8px 14px", fontSize: 13, fontWeight: 600, cursor: pageKe >= totalHalaman ? "not-allowed" : "pointer",
                }}
              >
                Berikutnya <ChevronRight size={15} />
              </button>
            </div>
          </div>
        )}
      </Card>
    </div>
  );
}

// ---------------------------------------------------------------------------
// LAYAR: LAPORAN (REDESIGN)
// ---------------------------------------------------------------------------
function LaporanScreen({ apiBaseUrl, token }) {
  const downloadReport = (format, status = "") => {
    let url = `${apiBaseUrl}/admin/laporan/${format}?token=${token}`;
    if (status) {
      url += `&status_verifikasi=${status}`;
    }
    window.open(url, '_blank');
  };

  return (
    <div>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", marginBottom: 20 }}>
        <div>
          <h2 style={{ fontSize: 24, fontWeight: 700, color: C.navyDeep }}>Laporan & Statistik</h2>
          <p style={{ color: C.inkSoft, fontSize: 14, marginTop: 4 }}>
            Unduh rekapitulasi data pendaftar dan hasil verifikasi O2SN.
          </p>
        </div>
      </div>

      <div style={{ display: "grid", gridTemplateColumns: "repeat(3, 1fr)", gap: 24 }}>
        <Card style={{ padding: 24, textAlign: "center", display: "flex", flexDirection: "column", alignItems: "center" }}>
          <PieChartIcon size={48} color={C.navy} style={{ marginBottom: 16 }} />
          <h3 style={{ fontSize: 16, fontWeight: 700, color: C.ink, marginBottom: 8, lineHeight: 1.4 }}>Rekap Seluruh<br/>Peserta</h3>
          <p style={{ fontSize: 13, color: C.inkSoft, marginBottom: 24 }}>Daftar semua pendaftar O2SN (semua status).</p>
          
          <div style={{ display: "flex", gap: 12, width: "100%" }}>
            <GhostButton onClick={() => downloadReport('pdf')} style={{ flex: 1, justifyContent: "center", border: `1px solid ${C.navy}`, color: C.navy }}>PDF</GhostButton>
            <PrimaryButton onClick={() => downloadReport('excel')} style={{ flex: 1, justifyContent: "center", background: "#107C41" }}>Excel</PrimaryButton>
          </div>
        </Card>

        <Card style={{ padding: 24, textAlign: "center", display: "flex", flexDirection: "column", alignItems: "center" }}>
          <ShieldCheck size={48} color={C.valid} style={{ marginBottom: 16 }} />
          <h3 style={{ fontSize: 16, fontWeight: 700, color: C.ink, marginBottom: 8, lineHeight: 1.4 }}>Peserta Lolos<br/>Verifikasi</h3>
          <p style={{ fontSize: 13, color: C.inkSoft, marginBottom: 24 }}>Hanya daftar peserta dengan status VALID.</p>
          
          <div style={{ display: "flex", gap: 12, width: "100%" }}>
            <GhostButton onClick={() => downloadReport('pdf', 'valid')} style={{ flex: 1, justifyContent: "center", border: `1px solid ${C.valid}`, color: C.valid }}>PDF</GhostButton>
            <PrimaryButton onClick={() => downloadReport('excel', 'valid')} style={{ flex: 1, justifyContent: "center", background: "#107C41" }}>Excel</PrimaryButton>
          </div>
        </Card>

        <Card style={{ padding: 24, textAlign: "center", display: "flex", flexDirection: "column", alignItems: "center" }}>
          <XCircle size={48} color={C.tidakValid} style={{ marginBottom: 16 }} />
          <h3 style={{ fontSize: 16, fontWeight: 700, color: C.ink, marginBottom: 8, lineHeight: 1.4 }}>Peserta Tidak<br/>Lolos</h3>
          <p style={{ fontSize: 13, color: C.inkSoft, marginBottom: 24 }}>Daftar peserta yang TIDAK VALID atau bermasalah.</p>
          
          <div style={{ display: "flex", gap: 12, width: "100%" }}>
            <GhostButton onClick={() => downloadReport('pdf', 'tidak_valid')} style={{ flex: 1, justifyContent: "center", border: `1px solid ${C.tidakValid}`, color: C.tidakValid }}>PDF</GhostButton>
            <PrimaryButton onClick={() => downloadReport('excel', 'tidak_valid')} style={{ flex: 1, justifyContent: "center", background: "#107C41" }}>Excel</PrimaryButton>
          </div>
        </Card>
      </div>
    </div>
  );
}

// ---------------------------------------------------------------------------
// LAYAR: PENGATURAN & BERITA (REDESIGN)
// ---------------------------------------------------------------------------
function PengaturanScreen({ api }) {
  const [pengaturan, setPengaturan] = useState({ buka_pendaftaran_peserta: true, akses_penilaian_juri: false, tampilkan_pengumuman_juara: false });
  const [memuatPengaturan, setMemuatPengaturan] = useState(true);
  const [toggleLoading, setToggleLoading] = useState("");

  const [judul, setJudul] = useState("");
  const [konten, setKonten] = useState("");
  const [kategori, setKategori] = useState("Pengumuman");
  const [file, setFile] = useState(null);
  
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [pesan, setPesan] = useState({ tipe: "", teks: "" });

  const muatPengaturan = useCallback(async () => {
    try {
      const res = await api("/pengaturan");
      if (res?.data) setPengaturan(res.data);
    } catch (_) {}
    setMemuatPengaturan(false);
  }, [api]);

  useEffect(() => { muatPengaturan(); }, [muatPengaturan]);

  const simpanToggle = async (field, value) => {
    setToggleLoading(field);
    try {
      const body = {};
      body[field] = value;
      const res = await api("/admin/pengaturan", {
        method: "PUT",
        body: JSON.stringify(body),
      });
      if (res?.data) setPengaturan(res.data);
      setPesan({ tipe: "success", teks: "Pengaturan tersimpan." });
      setTimeout(() => setPesan({ tipe: "", teks: "" }), 3000);
    } catch (err) {
      setPesan({ tipe: "error", teks: err.message || "Gagal menyimpan pengaturan." });
      setTimeout(() => setPesan({ tipe: "", teks: "" }), 4000);
    }
    setToggleLoading("");
  };

  const handlePostBerita = async (e) => {
    e.preventDefault();
    if (!judul || !konten) return setPesan({ tipe: "error", teks: "Judul dan konten wajib diisi." });

    setIsSubmitting(true);
    setPesan({ tipe: "", teks: "" });

    const formData = new FormData();
    formData.append("judul", judul);
    formData.append("konten", konten);
    formData.append("kategori", kategori);
    if (file) formData.append("gambar", file);

    try {
      await api("/admin/berita", {
        method: "POST",
        body: formData,
      });
      setPesan({ tipe: "success", teks: "Berita berhasil dipublikasikan!" });
      setJudul(""); setKonten(""); setFile(null);
    } catch (err) {
      setPesan({ tipe: "error", teks: err.message || "Gagal mempublikasikan berita." });
    } finally {
      setIsSubmitting(false);
    }
  };

  const ToggleSwitch = ({ field, label, desc }) => {
    const on = !!pengaturan[field];
    const loading = toggleLoading === field;
    return (
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", padding: "16px 0", borderBottom: `1px solid ${C.line}` }}>
        <div>
          <div style={{ fontWeight: 600, color: C.ink }}>{label}</div>
          <div style={{ fontSize: 13, color: C.inkSoft }}>{desc}</div>
        </div>
        <div
          onClick={() => !loading && simpanToggle(field, !on)}
          style={{
            width: 44, height: 24, borderRadius: 12,
            background: loading ? C.inkSoft : on ? C.valid : C.line,
            position: "relative", cursor: loading ? "wait" : "pointer",
            transition: "background 0.2s", opacity: loading ? 0.6 : 1,
          }}
        >
          <div style={{
            width: 20, height: 20, background: "#fff", borderRadius: "50%",
            position: "absolute", top: 2,
            left: on ? 22 : 2,
            transition: "left 0.2s",
            boxShadow: "0 1px 3px rgba(0,0,0,0.2)",
          }} />
        </div>
      </div>
    );
  };

  return (
    <div>
      <h2 style={{ fontSize: 24, fontWeight: 700, color: C.navyDeep, marginBottom: 24 }}>Pengaturan Sistem</h2>

      {pesan.teks && (
        <div style={{ marginBottom: 16, padding: 12, borderRadius: 8, fontSize: 14, background: pesan.tipe === "success" ? C.valid + "22" : C.tidakValid + "22", color: pesan.tipe === "success" ? C.valid : C.tidakValid }}>
          {pesan.teks}
        </div>
      )}

      <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 24 }}>
        {/* Kolom Kiri: Konfigurasi Sistem */}
        <Card style={{ padding: 24 }}>
          <h3 style={{ fontSize: 18, fontWeight: 700, color: C.ink, marginBottom: 20 }}>Konfigurasi Pendaftaran</h3>
          {memuatPengaturan ? (
            <div style={{ padding: 20, textAlign: "center", color: C.inkSoft }}>Memuat...</div>
          ) : (
            <>
              <ToggleSwitch field="buka_pendaftaran_peserta" label="Buka Pendaftaran Peserta" desc="Izinkan sekolah untuk mendaftar dan menambah peserta baru." />
              <ToggleSwitch field="akses_penilaian_juri" label="Akses Penilaian Juri" desc="Izinkan juri untuk mulai memasukkan nilai pada sistem." />
              <ToggleSwitch field="tampilkan_pengumuman_juara" label="Tampilkan Pengumuman Juara" desc="Publikasikan hasil akhir O2SN di portal publik." />
            </>
          )}
        </Card>

        {/* Kolom Kanan: Buat Berita / Pengumuman */}
        <Card style={{ padding: 24 }}>
          <h3 style={{ fontSize: 18, fontWeight: 700, color: C.ink, marginBottom: 20 }}>Publikasi Pengumuman</h3>

          <form onSubmit={handlePostBerita} style={{ display: "flex", flexDirection: "column", gap: 16 }}>
            <div>
              <label style={{ display: "block", fontSize: 13, fontWeight: 600, color: C.inkSoft, marginBottom: 8 }}>Judul Pengumuman</label>
              <input 
                type="text" 
                value={judul} 
                onChange={e => setJudul(e.target.value)} 
                placeholder="Contoh: Jadwal Pelaksanaan O2SN"
                style={{ width: "100%", padding: "10px 14px", borderRadius: 8, border: `1px solid ${C.line}` }} 
              />
            </div>
            
            <div style={{ display: "flex", gap: 16 }}>
              <div style={{ flex: 1 }}>
                <label style={{ display: "block", fontSize: 13, fontWeight: 600, color: C.inkSoft, marginBottom: 8 }}>Kategori</label>
                <select value={kategori} onChange={e => setKategori(e.target.value)} style={{ width: "100%", padding: "10px 14px", borderRadius: 8, border: `1px solid ${C.line}` }}>
                  <option value="Pengumuman">Pengumuman</option>
                  <option value="Berita">Berita</option>
                  <option value="Panduan">Panduan</option>
                </select>
              </div>
              <div style={{ flex: 1 }}>
                <label style={{ display: "block", fontSize: 13, fontWeight: 600, color: C.inkSoft, marginBottom: 8 }}>Gambar Poster (Opsional)</label>
                <input 
                  type="file" 
                  accept="image/*"
                  onChange={e => setFile(e.target.files[0])}
                  style={{ width: "100%", padding: "7px 14px", borderRadius: 8, border: `1px solid ${C.line}`, fontSize: 13 }} 
                />
              </div>
            </div>

            <div>
              <label style={{ display: "block", fontSize: 13, fontWeight: 600, color: C.inkSoft, marginBottom: 8 }}>Isi Konten</label>
              <textarea 
                rows={5}
                value={konten} 
                onChange={e => setKonten(e.target.value)} 
                placeholder="Tulis detail informasi di sini..."
                style={{ width: "100%", padding: "10px 14px", borderRadius: 8, border: `1px solid ${C.line}`, resize: "vertical" }} 
              />
            </div>

            <PrimaryButton type="submit" disabled={isSubmitting || !judul.trim() || !konten.trim()} style={{ background: C.navy, justifyContent: "center", marginTop: 8 }}>
              {isSubmitting ? <Loader2 size={18} className="spin" /> : <Newspaper size={18} />}
              Publikasikan ke Semua Pengguna
            </PrimaryButton>
          </form>
        </Card>
      </div>
    </div>
  );
}

// ---------------------------------------------------------------------------
// LAYAR: INFORMASI
// ---------------------------------------------------------------------------
function InformasiScreen({ api, currentUser, apiBaseUrl }) {
  const [informasi, setInformasi] = useState([]);
  const [memuat, setMemuat] = useState(true);
  const [error, setError] = useState("");
  const [dialogTerbuka, setDialogTerbuka] = useState(false);
  const [judul, setJudul] = useState("");
  const [isi, setIsi] = useState("");
  const [fileGambar, setFileGambar] = useState(null);
  const [menyimpan, setMenyimpan] = useState(false);
  const [formError, setFormError] = useState("");
  const [menghapusId, setMenghapusId] = useState(null);
  const [juaraList, setJuaraList] = useState([]);

  const reset = () => {
    setJudul(""); setIsi(""); setFormError(""); setDialogTerbuka(false); setFileGambar(null);
  };

  const muat = useCallback(async () => {
    setMemuat(true); setError("");
    try {
      const [resBerita, resJuara] = await Promise.all([
        api("/berita"),
        api("/juara-publik").catch(() => ({ data: [] })),
      ]);
      setInformasi(extractList(resBerita));
      setJuaraList(resJuara?.data?.data || []);
    } catch (e) {
      setError(e.message);
    } finally {
      setMemuat(false);
    }
  }, [api]);

  useEffect(() => { muat(); }, [muat]);

  const submit = async () => {
    if (!judul.trim() || !isi.trim()) return setFormError("Judul dan isi tidak boleh kosong");
    setMenyimpan(true);
    setFormError("");
    try {
      const formData = new FormData();
      formData.append("judul", judul);
      formData.append("konten", isi);
      formData.append("kategori", "Umum");
      if (fileGambar) formData.append("gambar", fileGambar);

      await api("/admin/berita", {
        method: "POST",
        body: formData,
      });
      reset();
      muat();
    } catch (e) {
      setFormError(e.message);
    } finally {
      setMenyimpan(false);
    }
  };

  const hapus = async (id) => {
    if (!window.confirm("Hapus postingan ini? Tindakan ini tidak dapat dibatalkan.")) return;
    setMenghapusId(id);
    try {
      await api(`/admin/berita/${id}`, { method: "DELETE" });
      muat();
    } catch (e) {
      alert("Gagal menghapus: " + e.message);
    } finally {
      setMenghapusId(null);
    }
  };

  return (
    <div>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
        <h2 style={{ fontSize: 22, fontWeight: 700, color: C.ink }}>Informasi O2SN</h2>
        {(currentUser.role === "admin_provinsi" || currentUser.role === "verifikator" || currentUser.role === "admin_verifikator") && (
          <PrimaryButton onClick={() => setDialogTerbuka(true)}><Plus size={16} /> Buat Postingan</PrimaryButton>
        )}
      </div>

      {memuat && <MuatData />}
      {error && <PesanError pesan={error} onCoba={muat} />}

      {!memuat && !error && (
        <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(320px, 1fr))", gap: 24, marginTop: 24 }}>
          {informasi.map((info) => {
            const baseUrl = apiBaseUrl.replace('/api/v1', '');
            const imageUrl = info.gambar_path ? `${baseUrl}/storage/${info.gambar_path.replace(/\\/g, '/')}` : null;
            
            return (
              <div 
                key={info._id || info.id} 
                style={{ 
                  background: "#fff", 
                  borderRadius: 16, 
                  border: `1px solid ${C.line}`,
                  boxShadow: "0 8px 24px rgba(11,24,48,0.04)",
                  overflow: "hidden",
                  display: "flex",
                  flexDirection: "column",
                  transition: "transform 0.2s ease, box-shadow 0.2s ease",
                  cursor: "pointer",
                }}
                onMouseEnter={(e) => {
                  e.currentTarget.style.transform = "translateY(-4px)";
                  e.currentTarget.style.boxShadow = "0 12px 32px rgba(11,24,48,0.08)";
                }}
                onMouseLeave={(e) => {
                  e.currentTarget.style.transform = "translateY(0)";
                  e.currentTarget.style.boxShadow = "0 8px 24px rgba(11,24,48,0.04)";
                }}
              >
                {imageUrl ? (
                  <div style={{ width: "100%", height: 240, background: "#f8fafc", position: "relative", display: "flex", justifyContent: "center", alignItems: "center", borderBottom: `1px solid ${C.line}` }}>
                    <img src={imageUrl} alt={info.judul} style={{ width: "100%", height: "100%", objectFit: "contain" }} />
                  </div>
                ) : (
                  <div style={{ width: "100%", height: 160, background: `linear-gradient(135deg, ${C.navy} 0%, #1e3a8a 100%)`, display: "flex", alignItems: "center", justifyContent: "center" }}>
                    <Newspaper size={48} color="rgba(255,255,255,0.2)" />
                  </div>
                )}
                
                <div style={{ padding: 24, display: "flex", flexDirection: "column", flexGrow: 1 }}>
                  <div style={{ display: "flex", alignItems: "center", gap: 8, marginBottom: 12 }}>
                    <div style={{ width: 24, height: 24, borderRadius: "50%", background: C.goldSoft, display: "flex", alignItems: "center", justifyContent: "center" }}>
                      <span style={{ fontSize: 10, fontWeight: 700, color: C.gold }}>{(info.penulis?.nama || "?")[0].toUpperCase()}</span>
                    </div>
                    <span style={{ fontSize: 13, fontWeight: 600, color: C.inkSoft }}>{info.penulis?.nama || "Admin O2SN"}</span>
                    {info.tanggal_publish && (
                      <>
                        <span style={{ fontSize: 10, color: C.line }}>•</span>
                        <span style={{ fontSize: 12, color: C.inkSoft }}>{new Date(info.tanggal_publish).toLocaleDateString("id-ID", { day: "numeric", month: "short", year: "numeric" })}</span>
                      </>
                    )}
                    {(currentUser.role === "admin_provinsi" || currentUser.role === "verifikator" || currentUser.role === "admin_verifikator") && (
                      <button
                        onClick={(e) => { e.stopPropagation(); hapus(info._id || info.id); }}
                        disabled={menghapusId === (info._id || info.id)}
                        title="Hapus postingan"
                        style={{
                          marginLeft: "auto",
                          display: "inline-flex", alignItems: "center", gap: 6,
                          padding: "6px 12px", borderRadius: 8, fontSize: 12.5, fontWeight: 600, cursor: "pointer",
                          background: "#fdecec", color: C.red, border: "1px solid #f3c6c6",
                        }}
                      >
                        {menghapusId === (info._id || info.id) ? <Loader2 size={13} className="spin" /> : <Trash2 size={13} />}
                        Hapus
                      </button>
                    )}
                  </div>
                  
                  <h3 style={{ fontSize: 18, fontWeight: 700, color: C.ink, marginBottom: 12, lineHeight: 1.3 }}>{info.judul}</h3>
                  <p style={{ fontSize: 14.5, color: C.inkSoft, lineHeight: 1.6, margin: 0, whiteSpace: "pre-wrap", flexGrow: 1 }}>
                    {info.konten}
                  </p>
                </div>
              </div>
            );
          })}
          {informasi.length === 0 && (
            <div style={{ gridColumn: "1 / -1", textAlign: "center", padding: "40px 0", color: C.inkSoft, background: "#fff", borderRadius: 16, border: `1px solid ${C.line}` }}>
              <Newspaper size={48} color={C.line} style={{ marginBottom: 16 }} />
              <p style={{ fontSize: 15, fontWeight: 500 }}>Belum ada postingan informasi.</p>
            </div>
          )}
        </div>
      )}

      {juaraList.length > 0 && (
        <div style={{ marginTop: 32 }}>
          <h2 style={{ fontSize: 20, fontWeight: 700, color: C.navyDeep, marginBottom: 16 }}>
            <span style={{ display: "inline-flex", alignItems: "center", gap: 8 }}>
              <Trophy size={20} /> Pengumuman Juara O2SN
            </span>
          </h2>
          <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(340px, 1fr))", gap: 16 }}>
            {juaraList.map((j, idx) => (
              <div key={j._id || idx} style={{ background: "#fff", borderRadius: 12, border: `1px solid ${C.line}`, overflow: "hidden" }}>
                <div style={{ background: `linear-gradient(135deg, ${C.navy}, ${C.navyDeep})`, padding: "14px 18px", color: "#fff" }}>
                  <div style={{ fontSize: 15, fontWeight: 700 }}>{j.cabang_lomba?.nama_cabang || "Cabang"}</div>
                </div>
                <div style={{ padding: 16, display: "flex", flexDirection: "column", gap: 10 }}>
                  {j.juara1_data && (
                    <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
                      <span style={{ width: 28, height: 28, borderRadius: "50%", background: "#FFD700", color: C.navyDeep, display: "flex", alignItems: "center", justifyContent: "center", fontSize: 13, fontWeight: 900 }}>1</span>
                      <div>
                        <div style={{ fontWeight: 700, fontSize: 14 }}>{j.juara1_data.nama_lengkap}</div>
                        {j.juara1_data.asal_sekolah && <div style={{ fontSize: 12, color: C.inkSoft }}>{j.juara1_data.asal_sekolah}</div>}
                      </div>
                    </div>
                  )}
                  {j.juara2_data && (
                    <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
                      <span style={{ width: 28, height: 28, borderRadius: "50%", background: "#C0C0C0", color: C.navyDeep, display: "flex", alignItems: "center", justifyContent: "center", fontSize: 13, fontWeight: 900 }}>2</span>
                      <div>
                        <div style={{ fontWeight: 700, fontSize: 14 }}>{j.juara2_data.nama_lengkap}</div>
                        {j.juara2_data.asal_sekolah && <div style={{ fontSize: 12, color: C.inkSoft }}>{j.juara2_data.asal_sekolah}</div>}
                      </div>
                    </div>
                  )}
                  {j.juara3_data && (
                    <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
                      <span style={{ width: 28, height: 28, borderRadius: "50%", background: "#CD7F32", color: "#fff", display: "flex", alignItems: "center", justifyContent: "center", fontSize: 13, fontWeight: 900 }}>3</span>
                      <div>
                        <div style={{ fontWeight: 700, fontSize: 14 }}>{j.juara3_data.nama_lengkap}</div>
                        {j.juara3_data.asal_sekolah && <div style={{ fontSize: 12, color: C.inkSoft }}>{j.juara3_data.asal_sekolah}</div>}
                      </div>
                    </div>
                  )}
                  {[j.harapan1_data, j.harapan2_data, j.harapan3_data].filter(Boolean).map((h, hi) => (
                    <div key={hi} style={{ display: "flex", alignItems: "center", gap: 10, opacity: 0.75 }}>
                      <span style={{ width: 28, height: 28, borderRadius: "50%", background: C.line, color: C.inkSoft, display: "flex", alignItems: "center", justifyContent: "center", fontSize: 11, fontWeight: 700 }}>H{hi + 1}</span>
                      <div>
                        <div style={{ fontWeight: 600, fontSize: 13 }}>{h.nama_lengkap}</div>
                        {h.asal_sekolah && <div style={{ fontSize: 11, color: C.inkSoft }}>{h.asal_sekolah}</div>}
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {dialogTerbuka && (
        <div
          style={{ position: "fixed", inset: 0, background: "rgba(11,24,48,0.55)", display: "flex", alignItems: "center", justifyContent: "center", zIndex: 50 }}
          onClick={() => setDialogTerbuka(false)}
        >
          <div onClick={(e) => e.stopPropagation()} style={{ background: "#fff", borderRadius: 14, padding: 26, width: 460, maxWidth: "90vw" }}>
            <h3 style={{ fontSize: 17, fontWeight: 700, color: C.ink }}>Buat Postingan Baru</h3>
            <div style={{ display: "flex", flexDirection: "column", gap: 12, marginTop: 16 }}>
              <Field label="Judul Postingan" value={judul} onChange={setJudul} />
              <label style={{ display: "flex", flexDirection: "column", gap: 6 }}>
                <span style={{ fontSize: 13, fontWeight: 600, color: C.ink }}>Gambar Lampiran</span>
                <input type="file" accept=".jpg,.jpeg,.png,.webp" onChange={(e) => setFileGambar(e.target.files?.[0])} style={{ padding: "8px", border: `1px solid ${C.line}`, borderRadius: 8, fontSize: 13 }} />
              </label>
              <label style={{ display: "flex", flexDirection: "column", gap: 6 }}>
                <span style={{ fontSize: 13, fontWeight: 600, color: C.ink }}>Isi Postingan *</span>
                <textarea
                  value={isi} onChange={(e) => setIsi(e.target.value)} rows={4}
                  style={{ padding: "10px 12px", borderRadius: 8, border: `1px solid ${C.line}`, fontSize: 14, fontFamily: "inherit", resize: "vertical" }}
                />
              </label>
            </div>
            {formError && <p style={{ color: C.tidakValid, fontSize: 13, marginTop: 8 }}>{formError}</p>}
            <div style={{ display: "flex", gap: 10, justifyContent: "flex-end", marginTop: 18 }}>
              <GhostButton onClick={() => setDialogTerbuka(false)}>Batal</GhostButton>
              <PrimaryButton onClick={submit} disabled={menyimpan}>
                {menyimpan && <Loader2 size={16} className="spin" />}
                Posting
              </PrimaryButton>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

// ---------------------------------------------------------------------------
// LAYAR: PROFIL
// ---------------------------------------------------------------------------
function ProfilScreen({ api, apiBaseUrl, currentUser, onLogout, setCurrentUser }) {
  const [peserta, setPeserta] = useState([]);
  const [memuat, setMemuat] = useState(true);
  const [showEditProfil, setShowEditProfil] = useState(false);
  const [showGantiPass, setShowGantiPass] = useState(false);
  const [namaEdit, setNamaEdit] = useState(currentUser.nama || "");
  const [fotoEdit, setFotoEdit] = useState(null);
  const [passLama, setPassLama] = useState("");
  const [passBaru, setPassBaru] = useState("");
  const [passKonfirm, setPassKonfirm] = useState("");
  const [prosesEdit, setProsesEdit] = useState(false);
  const [q, setQ] = useState("");
  const [fStatus, setFStatus] = useState("semua");
  const [hal, setHal] = useState(1);
  const [hoverBtn, setHoverBtn] = useState(null);
  const [fadeIn, setFadeIn] = useState(false);
  const [rekapDash, setRekapDash] = useState({ valid: 0, tidak_valid: 0, kurang_syarat: 0, menunggu: 0 });

  useEffect(() => {
    api("/peserta?per_page=10000").then(res => setPeserta(extractList(res))).catch(() => {}).finally(() => setMemuat(false));
    api("/dashboard/statistik").then(res => {
      const d = res?.data ?? {};
      setRekapDash({
        valid: d.valid ?? 0,
        tidak_valid: d.tidak_valid ?? 0,
        kurang_syarat: (d.kurang_syarat ?? 0) + (d.belum_valid ?? 0) + (d.perlu_review ?? 0),
        menunggu: d.menunggu ?? 0,
      });
    }).catch(() => {});
  }, [api]);

  useEffect(() => {
    const t = setTimeout(() => setFadeIn(true), 50);
    return () => clearTimeout(t);
  }, []);

  const keluar = async () => {
    try { await api("/logout", { method: "POST" }); } catch (e) {}
    onLogout();
  };

  const submitEditProfil = async (e) => {
    e.preventDefault();
    setProsesEdit(true);
    try {
      const formData = new FormData();
      formData.append("nama", namaEdit);
      if (fotoEdit) formData.append("foto_profil", fotoEdit);
      await api("/user/profile", { method: "POST", body: formData });
      const meData = await api("/me");
      if (meData && meData.user && setCurrentUser) setCurrentUser(meData.user);
      alert("Profil berhasil diperbarui!");
      setShowEditProfil(false);
    } catch (err) {
      alert("Gagal: " + err.message);
    } finally {
      setProsesEdit(false);
    }
  };

  const submitGantiPass = async (e) => {
    e.preventDefault();
    if (passBaru !== passKonfirm) return alert("Konfirmasi kata sandi tidak cocok!");
    setProsesEdit(true);
    try {
      await api("/user/password", { method: "PUT", body: JSON.stringify({ old_password: passLama, new_password: passBaru }) });
      alert("Kata sandi berhasil diubah!");
      setShowGantiPass(false);
      setPassLama(""); setPassBaru(""); setPassKonfirm("");
    } catch (err) {
      alert("Gagal: " + err.message);
    } finally {
      setProsesEdit(false);
    }
  };

  const roleLabel = currentUser.role === "admin_verifikator" ? "Admin Verifikator"
                  : currentUser.role === "admin_provinsi" ? "Admin Provinsi"
                  : currentUser.role === "juri" ? "Dewan Juri"
                  : "Operator Sekolah";

  const getFotoUrl = () => {
    if (!currentUser.foto_profil) return null;
    if (currentUser.foto_profil.startsWith('http')) return currentUser.foto_profil;
    try {
      const url = new URL(apiBaseUrl || "/api/v1");
      return `${url.origin}${currentUser.foto_profil}`;
    } catch (e) {
      return currentUser.foto_profil;
    }
  };

  const filtered = useMemo(() => {
    let data = peserta;
    if (q) {
      const low = q.toLowerCase();
      data = data.filter(p => {
        const nama = (p.nama || p.nama_lengkap || "").toLowerCase();
        const cabang = (typeof p.cabang_lomba === "string" ? p.cabang_lomba : p.cabang_lomba?.nama_cabang || "").toLowerCase();
        const sekolah = (p.asal_sekolah || p.sekolah?.nama_sekolah || "").toLowerCase();
        return nama.includes(low) || cabang.includes(low) || sekolah.includes(low);
      });
    }
    if (fStatus !== "semua") {
      data = data.filter(p => resolveStatus(p) === fStatus);
    }
    return data;
  }, [peserta, q, fStatus]);

  const perHal = 10;
  const totalHal = Math.max(1, Math.ceil(filtered.length / perHal));
  const halData = filtered.slice((hal - 1) * perHal, hal * perHal);

  const btnStyle = (key, base) => ({
    padding: "10px 20px", fontSize: 13.5, fontWeight: 600, borderRadius: 8,
    display: "flex", alignItems: "center", justifyContent: "center", gap: 8,
    cursor: "pointer", transition: "all 0.2s",
    ...(hoverBtn === key ? base.hover : base.normal)
  });

  return (
    <div style={{ width: "100%", maxWidth: 960, margin: "0 auto", opacity: fadeIn ? 1 : 0, transform: fadeIn ? "translateY(0)" : "translateY(12px)", transition: "opacity 0.3s ease, transform 0.3s ease" }}>

      {/* ── HEADER ── */}
      <div style={{
        background: `radial-gradient(circle at 30% 20%, ${C.gold}22, transparent 60%), linear-gradient(160deg, ${C.navyDeep} 0%, ${C.navy} 55%, #1A3157 100%)`,
        borderRadius: 16, padding: "36px 32px", marginBottom: 24,
        display: "flex", alignItems: "center", gap: 28, flexWrap: "wrap"
      }}>
        <div style={{ width: 120, height: 120, borderRadius: "50%", background: "rgba(255,255,255,0.08)", display: "flex", alignItems: "center", justifyContent: "center", border: `3px solid ${C.gold}`, boxShadow: `0 0 24px ${C.gold}33`, flexShrink: 0, overflow: "hidden" }}>
          {getFotoUrl() ? (
            <img src={getFotoUrl()} alt="Profil" style={{ width: "100%", height: "100%", objectFit: "cover" }} />
          ) : (
            <UserCircle2 size={56} color="rgba(255,255,255,0.6)" />
          )}
        </div>
        <div style={{ flex: 1, minWidth: 200 }}>
          <h1 style={{ fontSize: 26, fontWeight: 800, color: "#fff", margin: 0 }}>{currentUser.nama}</h1>
          <p style={{ fontSize: 14, color: C.gold, fontWeight: 600, margin: "6px 0 12px" }}>{roleLabel}</p>
          <span style={{ display: "inline-flex", alignItems: "center", gap: 6, background: "rgba(255,255,255,0.12)", backdropFilter: "blur(8px)", color: "#fff", padding: "5px 14px", borderRadius: 999, fontSize: 12.5, fontWeight: 500 }}>
            <School size={13} /> {currentUser.nama_sekolah_atau_instansi || "Tidak Ada Instansi"}
          </span>
        </div>
      </div>

      {/* ── STAT CARDS ── */}
      <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(180px, 1fr))", gap: 14, marginBottom: 24 }}>
        {[
          { val: rekapDash.valid, label: "Data Valid", bg: C.valid, icon: <CheckCircle2 size={20} color="#fff" /> },
          { val: rekapDash.tidak_valid, label: "Data Tidak Valid", bg: C.tidakValid, icon: <XCircle size={20} color="#fff" /> },
          { val: rekapDash.kurang_syarat, label: "Kurang Memenuhi Syarat", bg: C.kurang, icon: <AlertTriangle size={20} color="#fff" /> },
          { val: rekapDash.menunggu, label: "Menunggu Verifikasi", bg: C.menunggu, icon: <Clock size={20} color="#fff" /> },
        ].map((s, i) => (
          <Card key={i} style={{ padding: 18, display: "flex", alignItems: "center", gap: 14 }}>
            <div style={{ width: 42, height: 42, borderRadius: 10, background: s.bg, display: "flex", alignItems: "center", justifyContent: "center", flexShrink: 0 }}>{s.icon}</div>
            <div>
              <div style={{ fontSize: 26, fontWeight: 800, color: C.ink }}>{s.val}</div>
              <div style={{ fontSize: 12.5, color: C.inkSoft, marginTop: 2 }}>{s.label}</div>
            </div>
          </Card>
        ))}
      </div>

      {/* ── BUTTONS ── */}
      <div style={{ display: "flex", gap: 12, marginBottom: 24, flexWrap: "wrap" }}>
        <button
          onClick={() => setShowEditProfil(true)}
          onMouseEnter={() => setHoverBtn("edit")}
          onMouseLeave={() => setHoverBtn(null)}
          style={btnStyle("edit", {
            normal: { background: C.navyDeep, color: "#fff", border: "none" },
            hover: { background: C.navy, color: "#fff", border: "none", transform: "translateY(-1px)", boxShadow: `0 4px 12px ${C.navy}44` }
          })}
        >
          <Pencil size={15} /> Edit Profil
        </button>
        <button
          onClick={() => setShowGantiPass(true)}
          onMouseEnter={() => setHoverBtn("pass")}
          onMouseLeave={() => setHoverBtn(null)}
          style={btnStyle("pass", {
            normal: { background: "transparent", color: C.navyDeep, border: `1.5px solid ${C.navyDeep}33` },
            hover: { background: C.navyDeep + "0A", color: C.navyDeep, border: `1.5px solid ${C.navyDeep}`, transform: "translateY(-1px)" }
          })}
        >
          <ShieldCheck size={15} /> Ganti Password
        </button>
        <button
          onClick={keluar}
          onMouseEnter={() => setHoverBtn("keluar")}
          onMouseLeave={() => setHoverBtn(null)}
          style={btnStyle("keluar", {
            normal: { background: "transparent", color: "#DC2626", border: "1.5px solid #FCA5A5" },
            hover: { background: "#DC2626", color: "#fff", border: "1.5px solid #DC2626", transform: "translateY(-1px)", boxShadow: "0 4px 12px #DC262644" }
          })}
        >
          <LogOut size={15} /> Keluar
        </button>
      </div>

      {/* ── TABLE ── */}
      <Card style={{ overflow: "hidden" }}>
        <div style={{ padding: "16px 20px", borderBottom: `1px solid ${C.line}`, display: "flex", gap: 12, alignItems: "center", flexWrap: "wrap" }}>
          <div style={{ position: "relative", flex: "1 1 200px" }}>
            <Search size={15} color={C.inkSoft} style={{ position: "absolute", left: 12, top: "50%", transform: "translateY(-50%)" }} />
            <input
              placeholder="Cari nama, cabang, atau sekolah..."
              value={q}
              onChange={e => { setQ(e.target.value); setHal(1); }}
              style={{ width: "100%", padding: "9px 12px 9px 34px", fontSize: 13.5, border: `1px solid ${C.line}`, borderRadius: 8, outline: "none", background: C.paper, boxSizing: "border-box" }}
            />
          </div>
          <select
            value={fStatus}
            onChange={e => { setFStatus(e.target.value); setHal(1); }}
            style={{ padding: "9px 12px", fontSize: 13.5, border: `1px solid ${C.line}`, borderRadius: 8, background: C.paper, color: C.ink, cursor: "pointer" }}
          >
            <option value="semua">Semua Status</option>
            <option value="valid">Valid</option>
            <option value="tidak_valid">Tidak Valid</option>
            <option value="kurang_syarat">Kurang Syarat</option>
            <option value="menunggu">Menunggu</option>
          </select>
        </div>

        {memuat ? (
          <div style={{ padding: 40 }}><MuatData /></div>
        ) : (
          <div style={{ overflowX: "auto" }}>
            <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 13.5 }}>
              <thead>
                <tr style={{ background: "#F6F5F1", textAlign: "left" }}>
                  {["#", "Nama Peserta", "Asal Sekolah", "Cabang", "Status"].map((h, i) => (
                    <th key={h} style={{ padding: "12px 16px", color: C.inkSoft, fontWeight: 600, borderBottom: `1px solid ${C.line}` }}>{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {halData.length === 0 ? (
                  <tr><td colSpan={5} style={{ padding: "40px 16px", textAlign: "center", color: C.inkSoft }}>Tidak ada data ditemukan.</td></tr>
                ) : (
                  halData.map((p, i) => {
                    const cabangName = typeof p.cabang_lomba === "string" ? p.cabang_lomba : p.cabang_lomba?.nama_cabang;
                    return (
                      <tr key={p._id || p.id} style={{ borderTop: `1px solid ${C.line}`, transition: "background 0.15s", cursor: "default" }}
                          onMouseEnter={e => e.currentTarget.style.background = "#F9FAFB"}
                          onMouseLeave={e => e.currentTarget.style.background = "transparent"}>
                        <td style={{ padding: "12px 16px", color: C.inkSoft }}>{(hal - 1) * perHal + i + 1}</td>
                        <td style={{ padding: "12px 16px", fontWeight: 600 }}>{p.nama || p.nama_lengkap}</td>
                        <td style={{ padding: "12px 16px", color: C.inkSoft }}>{p.asal_sekolah || p.sekolah?.nama_sekolah || "-"}</td>
                        <td style={{ padding: "12px 16px", color: C.inkSoft }}>{cabangName || "-"}</td>
                        <td style={{ padding: "12px 16px" }}><Badge status={resolveStatus(p)} /></td>
                      </tr>
                    );
                  })
                )}
              </tbody>
            </table>
          </div>
        )}

        {/* Pagination */}
        {filtered.length > perHal && (
          <div style={{ padding: "12px 20px", borderTop: `1px solid ${C.line}`, display: "flex", alignItems: "center", justifyContent: "space-between", flexWrap: "wrap", gap: 8 }}>
            <span style={{ fontSize: 13, color: C.inkSoft }}>
              Menampilkan {(hal - 1) * perHal + 1}–{Math.min(hal * perHal, filtered.length)} dari {filtered.length}
            </span>
            <div style={{ display: "flex", gap: 6 }}>
              <button disabled={hal <= 1} onClick={() => setHal(h => h - 1)}
                style={{ padding: "6px 12px", fontSize: 13, border: `1px solid ${C.line}`, borderRadius: 6, background: "#fff", cursor: hal <= 1 ? "not-allowed" : "pointer", opacity: hal <= 1 ? 0.4 : 1, display: "flex", alignItems: "center", gap: 4 }}>
                <ChevronLeft size={14} /> Prev
              </button>
              {Array.from({ length: totalHal }, (_, i) => i + 1).filter(h => h === 1 || h === totalHal || Math.abs(h - hal) <= 2).map((h, idx, arr) => (
                <React.Fragment key={h}>
                  {idx > 0 && h - arr[idx - 1] > 1 && <span style={{ padding: "6px 4px", fontSize: 13, color: C.inkSoft }}>...</span>}
                  <button onClick={() => setHal(h)}
                    style={{ padding: "6px 11px", fontSize: 13, fontWeight: h === hal ? 700 : 400, border: `1px solid ${h === hal ? C.navy : C.line}`, borderRadius: 6, background: h === hal ? C.navy : "#fff", color: h === hal ? "#fff" : C.ink, cursor: "pointer" }}>
                    {h}
                  </button>
                </React.Fragment>
              ))}
              <button disabled={hal >= totalHal} onClick={() => setHal(h => h + 1)}
                style={{ padding: "6px 12px", fontSize: 13, border: `1px solid ${C.line}`, borderRadius: 6, background: "#fff", cursor: hal >= totalHal ? "not-allowed" : "pointer", opacity: hal >= totalHal ? 0.4 : 1, display: "flex", alignItems: "center", gap: 4 }}>
                Next <ChevronRight size={14} />
              </button>
            </div>
          </div>
        )}
      </Card>

      {/* ── MODAL EDIT PROFIL ── */}
      {showEditProfil && (
        <div style={{ position: "fixed", top: 0, left: 0, width: "100%", height: "100%", background: "rgba(0,0,0,0.5)", display: "flex", alignItems: "center", justifyContent: "center", zIndex: 9999 }}>
          <Card style={{ width: 400, padding: 24 }}>
            <h3 style={{ fontSize: 18, fontWeight: 700, marginBottom: 16 }}>Edit Profil</h3>
            <form onSubmit={submitEditProfil} style={{ display: "flex", flexDirection: "column", gap: 16 }}>
              <Field label="Nama Lengkap" value={namaEdit} onChange={setNamaEdit} required />
              <div style={{ display: "flex", flexDirection: "column", gap: 6 }}>
                <label style={{ fontSize: 13, fontWeight: 600, color: C.ink }}>Foto Profil (Opsional)</label>
                <input type="file" accept="image/*" onChange={e => setFotoEdit(e.target.files[0])} style={{ fontSize: 13 }} />
              </div>
              <div style={{ display: "flex", gap: 12, marginTop: 8 }}>
                <GhostButton type="button" onClick={() => setShowEditProfil(false)} style={{ flex: 1, justifyContent: "center" }}>Batal</GhostButton>
                <PrimaryButton type="submit" disabled={prosesEdit} style={{ flex: 1, justifyContent: "center" }}>
                  {prosesEdit ? "Menyimpan..." : "Simpan"}
                </PrimaryButton>
              </div>
            </form>
          </Card>
        </div>
      )}

      {/* ── MODAL GANTI PASSWORD ── */}
      {showGantiPass && (
        <div style={{ position: "fixed", top: 0, left: 0, width: "100%", height: "100%", background: "rgba(0,0,0,0.5)", display: "flex", alignItems: "center", justifyContent: "center", zIndex: 9999 }}>
          <Card style={{ width: 400, padding: 24 }}>
            <h3 style={{ fontSize: 18, fontWeight: 700, marginBottom: 16 }}>Ganti Password</h3>
            <form onSubmit={submitGantiPass} style={{ display: "flex", flexDirection: "column", gap: 16 }}>
              <Field label="Password Lama" type="password" value={passLama} onChange={setPassLama} required />
              <Field label="Password Baru" type="password" value={passBaru} onChange={setPassBaru} required />
              <Field label="Konfirmasi Password Baru" type="password" value={passKonfirm} onChange={setPassKonfirm} required />
              <div style={{ display: "flex", gap: 12, marginTop: 8 }}>
                <GhostButton type="button" onClick={() => setShowGantiPass(false)} style={{ flex: 1, justifyContent: "center" }}>Batal</GhostButton>
                <PrimaryButton type="submit" disabled={prosesEdit} style={{ flex: 1, justifyContent: "center" }}>
                  {prosesEdit ? "Menyimpan..." : "Simpan"}
                </PrimaryButton>
              </div>
            </form>
          </Card>
        </div>
      )}
    </div>
  );
}

// ---------------------------------------------------------------------------
// HELPER: Format Skor Bulu Tangkis (Menang-Kalah)
// ---------------------------------------------------------------------------
const formatBuluTangkis = (p, raw = null, aspekList = null) => {
  let pWins = 0;
  let lWins = 0;
  for (const gameNum of ["1", "2", "3"]) {
    let skorP = 0, skorL = 0;
    
    if (raw && aspekList) {
      const aspP = aspekList.find(a => a.nama_aspek === `Game ${gameNum} Peserta`);
      const aspL = aspekList.find(a => a.nama_aspek === `Game ${gameNum} Lawan`);
      if (aspP && aspL) {
        skorP = parseFloat(raw[aspP._id || aspP.id] || 0);
        skorL = parseFloat(raw[aspL._id || aspL.id] || 0);
      }
    } else if (p?.penilaian?.nilai_per_aspek) {
      const npP = p.penilaian.nilai_per_aspek.find(n => n.nama_aspek === `Game ${gameNum} Peserta`);
      const npL = p.penilaian.nilai_per_aspek.find(n => n.nama_aspek === `Game ${gameNum} Lawan`);
      if (npP) skorP = npP.nilai_num;
      if (npL) skorL = npL.nilai_num;
    }

    if (skorP > 0 || skorL > 0) {
      if (skorP > skorL) pWins++;
      else if (skorL > skorP) lWins++;
    }
  }
  return `${pWins}-${lWins}`;
};

// ---------------------------------------------------------------------------
// HELPER: Skema lomba siap pakai
// ---------------------------------------------------------------------------
const getCompetitionSchema = (namaCabang = "") => {
  const lower = String(namaCabang || "").toLowerCase();

  if (lower.includes("renang")) {
    return { mode: "seri", label: "Sistem Seri", usesBracket: false, usesRounds: true };
  }

  if (lower.includes("senam")) {
    return { mode: "individual", label: "Penilaian Individual", usesBracket: false, usesRounds: false };
  }

  if (
    lower.includes("bulu tangkis") ||
    lower.includes("pencak silat") ||
    lower.includes("karate") ||
    lower.includes("atletik") ||
    lower.includes("panjat tebing") ||
    lower.includes("panjat")
  ) {
    return {
      mode: "bagan",
      label: "Pertandingan 1 vs 1",
      usesBracket: true,
      usesRounds: true,
      ignoreBackendBracket: false,
    };
  }

  return { mode: "individual", label: "Penilaian Individual", usesBracket: false, usesRounds: false };
};

const getPesertaId = (p) => (p && (p._id || p.id)) || "";

const sortByNomorBaganDesc = (grouped) => {
  const maxBagan = (arr) => arr.reduce((mx, x) => Math.max(mx, Number(x.nomor_bagan) || 0), 0);
  return Object.keys(grouped).sort((a, b) => maxBagan(grouped[b]) - maxBagan(grouped[a]));
};

const ambilPertandinganBabakAwal = (pertandingan = []) => {
  if (!Array.isArray(pertandingan) || pertandingan.length === 0) return [];
  const grouped = {};
  pertandingan.forEach((mm) => {
    const b = mm.babak || "Penyisihan";
    (grouped[b] = grouped[b] || []).push(mm);
  });
  const babakAwal = sortByNomorBaganDesc(grouped)[0];
  return grouped[babakAwal] || [];
};

// ---------------------------------------------------------------------------
// LAYAR: PENILAIAN JURI (REDESIGN - HORIZONTAL)
// ---------------------------------------------------------------------------
function PenilaianJuriScreen({ api }) {
  const [peserta, setPeserta] = useState([]);
  const [cabang, setCabang] = useState([]);
  const [aspek, setAspek] = useState([]);
  const [filterCabang, setFilterCabang] = useState("");
  const [babak, setBabak] = useState("");
  const [listBabak, setListBabak] = useState([]);
  const [memuat, setMemuat] = useState(true);
  const [error, setError] = useState(null);
  const [nilaiInput, setNilaiInput] = useState({});
  const [menyimpan, setMenyimpan] = useState(null);
  const [seriStruktur, setSeriStruktur] = useState([]);
  const [matchStruktur, setMatchStruktur] = useState([]);
  const [selesaiStruktur, setSelesaiStruktur] = useState([]);
  const [isSeri, setIsSeri] = useState(false);
  const [modeLangsung, setModeLangsung] = useState(false);
  const [aksesPenilaian, setAksesPenilaian] = useState(true);


  const muat = useCallback(async (savedPid = null) => {
    if (!savedPid) setMemuat(true); // Jangan tampilkan loading penuh jika hanya menyimpan 1 baris
    setError(null);
    try {
      const cData = await api("/cabang-lomba");
      const listCabang = extractList(cData);
      setCabang(listCabang);

      api("/pengaturan").then(res => {
        setAksesPenilaian(res?.data?.akses_penilaian_juri === true);
      }).catch(() => {});
      
      let aktifCabang = filterCabang;
      if (!aktifCabang && listCabang.length > 0) {
        aktifCabang = listCabang[0]._id;
        setFilterCabang(aktifCabang);
      }

      if (aktifCabang) {
        // Ambil SEMUA data tanpa filter babak agar riwayat_penilaian lengkap untuk bracket
        let pData, aData, ptData;
        try {
          [pData, aData, ptData] = await Promise.all([
            api("/juri/penilaian?cabang_lomba_id=" + aktifCabang),
            api("/juri/aspek-penilaian?cabang_lomba_id=" + aktifCabang),
            api("/juri/pertandingan?cabang_lomba_id=" + aktifCabang).catch(() => ({ data: [] }))
          ]);
        } catch (e) {
          throw new Error("Gagal mengambil data dari server");
        }
        
        let listPeserta = extractList(pData);
        const listAspek = extractList(aData);
        const listPertandingan = extractList(ptData) || [];
        // Tukar posisi "Lawan" dan "Catatan Waktu" jika keduanya ada
        const idxLawan = listAspek.findIndex(a => a.nama_aspek && a.nama_aspek.includes("Lawan"));
        const idxWaktu = listAspek.findIndex(a => a.nama_aspek === "Catatan Waktu");
        if (idxLawan !== -1 && idxWaktu !== -1) {
          const temp = listAspek[idxLawan];
          listAspek[idxLawan] = listAspek[idxWaktu];
          listAspek[idxWaktu] = temp;
        }
        setAspek(listAspek);

        // Klasifikasi cabor:
        //  • Bagan gugur 1 vs 1 (head-to-head): Bulu Tangkis, Pencak Silat,
        //    Karate (skor game/poin), Atletik (waktu tercepat lanjut) — juri
        //    menilai pertandingan yang SUDAH dijadwalkan bagan (tanpa pilih lawan).
        //  • Seri/heat: Renang — waktu terbaik per seri lanjut.
        //  • Langsung/ranking: Senam, Panjat Tebing — penilaian individual,
        //    TIDAK memakai bagan lawan-melawan.
        const namaCabangAktif = listCabang.find(c => c._id === aktifCabang)?.nama_cabang || "";
        const skemaLomba = getCompetitionSchema(namaCabangAktif);
        const isCabangBagan = skemaLomba.mode === "bagan";
        const isModeSeri = skemaLomba.mode === "seri";
        const isModeLangsung = skemaLomba.mode === "individual";
        setIsSeri(isModeSeri);
        setModeLangsung(isModeLangsung);

        const waktuMode = listAspek.some(a => a.tipe_input === "waktu");
        let activeBabak = babak;

        if (isModeSeri) {
          // ── RENANG: sistem seri/heat ─────────────────────────────────────
          const bracketRounds = generateRenangRounds(listPeserta, waktuMode);
          setListBabak(bracketRounds.map(r => r.namaBabak));
          activeBabak = babak;
          if (!activeBabak || !bracketRounds.some(r => r.namaBabak === activeBabak)) {
            activeBabak = bracketRounds[0]?.namaBabak || "";
            setBabak(activeBabak);
          }
          const currentRound = bracketRounds.find(r => r.namaBabak === activeBabak);
          if (currentRound) {
            const aktifIds = new Set();
            (currentRound.heats || []).forEach(heat => heat.forEach(p => aktifIds.add(getPesertaId(p))));
            listPeserta = listPeserta.filter(p => aktifIds.has(getPesertaId(p)));
            setSeriStruktur(currentRound.heats || []);
            setMatchStruktur([]);
          } else {
            listPeserta = [];
            setSeriStruktur([]);
            setMatchStruktur([]);
          }
        } else if (isCabangBagan) {
          // ── CABOR BAGAN GUGUR: pasangan resmi dari bagan backend ─────────
          // Antrian juri = status "menunggu" / "berlangsung" SAJA (BYE sudah
          // dihapus server). Pasangan sudah ditentukan sistem, juri tidak
          // memilih lawan sendiri.
          const normMatch = (mm) => ({
            ...mm,
            _id: mm._id || mm.id,
            p1: mm.peserta1 || null,
            p2: mm.peserta2 || null,
            winner: mm.pemenang || null,
          });
          const daftarBabakLengkap = Array.isArray(ptData?.babak_list) ? ptData.babak_list : [];
          if (!skemaLomba.ignoreBackendBracket && (listPertandingan.length > 0 || daftarBabakLengkap.length > 0)) {
            // Antrian juri = status menunggu/berlangsung SAJA; yang sudah
            // selesai dipisah agar tetap ditampilkan read-only di bawah.
            const antriMatches = listPertandingan.filter(mm => mm.status === "menunggu" || mm.status === "berlangsung");
            const selesaiMatches = listPertandingan.filter(mm => mm.status === "selesai" || mm.status === "bye");
            const grouped = {};
            antriMatches.forEach(mm => {
              const b = mm.babak || "Penyisihan";
              (grouped[b] = grouped[b] || []).push(normMatch(mm));
            });
            const groupedSelesai = {};
            selesaiMatches.forEach(mm => {
              const b = mm.babak || "Penyisihan";
              (groupedSelesai[b] = groupedSelesai[b] || []).push(normMatch(mm));
            });
            const maxBagan = arr => arr.reduce((mx, x) => Math.max(mx, Number(x.nomor_bagan) || 0), 0);
            // Dropdown babak: pakai daftar lengkap dari backend (babak awal → Final)
            // agar babak yang belum punya pertandingan siap-dinilai tetap tampil.
            const babakDariAntrian = Object.keys(grouped).sort((a, b) => maxBagan(grouped[b]) - maxBagan(grouped[a]));
            const babakOrder = daftarBabakLengkap.length > 0 ? daftarBabakLengkap : babakDariAntrian;
            setListBabak(babakOrder);
            activeBabak = babak;
            if (!activeBabak || !babakOrder.includes(activeBabak)) {
              // Default ke babak PERTAMA yang masih punya match (jangan babak
              // kosong seperti "64 Besar" yang semua match-nya sudah selesai).
              const babakBerisi = babakOrder.find(b => (grouped[b] || []).length > 0);
              activeBabak = babakBerisi || babakOrder[0] || "";
              setBabak(activeBabak);
            }
            const currentMatches = grouped[activeBabak] || [];
            setMatchStruktur(currentMatches);
            const selesaiMatchesThisRound = groupedSelesai[activeBabak] || [];
            setSelesaiStruktur(selesaiMatchesThisRound);
            setSeriStruktur([]);
            const activeIds = new Set();
            currentMatches.forEach(m => {
              if (m.p1) activeIds.add(getPesertaId(m.p1));
              if (m.p2) activeIds.add(getPesertaId(m.p2));
            });
            selesaiMatchesThisRound.forEach(m => {
              if (m.p1) activeIds.add(getPesertaId(m.p1));
              if (m.p2) activeIds.add(getPesertaId(m.p2));
            });
            listPeserta = listPeserta.filter(p => activeIds.has(getPesertaId(p)));
          } else {
            // Fallback: belum ada bagan resmi → skeleton lama (pra-generate).
            const pertandinganUntukSkeleton = (() => {
              if (!skemaLomba.ignoreBackendBracket || listPertandingan.length === 0) return listPertandingan;
              return ambilPertandinganBabakAwal(listPertandingan);
            })();
            const bracketRounds = generateBracketSkeleton(listPeserta, waktuMode, [], "auto", pertandinganUntukSkeleton);
            
            const babakDariSkeleton = bracketRounds.map(r => r.namaBabak);
            setListBabak(babakDariSkeleton);
            setSelesaiStruktur([]);
            activeBabak = babak;
            if (!activeBabak || !babakDariSkeleton.includes(activeBabak)) {
              activeBabak = babakDariSkeleton[0] || "";
              setBabak(activeBabak);
            }
            const currentRound = bracketRounds.find(r => r.namaBabak === activeBabak);
            if (currentRound) {
              const aktifIds = new Set();
              (currentRound.matches || []).forEach(m => {
                if (m.p1) aktifIds.add(getPesertaId(m.p1));
                if (m.p2) aktifIds.add(getPesertaId(m.p2));
              });
              listPeserta = listPeserta.filter(p => aktifIds.has(getPesertaId(p)));
              setMatchStruktur(currentRound.matches || []);
              setSeriStruktur([]);
            } else {
              listPeserta = [];
              setMatchStruktur([]);
              setSeriStruktur([]);
            }
            }
        }

        // Mode individual (Senam, Panjat Tebing): tanpa daftar babak maupun
        // pasangan match — tampilkan semua peserta, nilai tersimpan dibaca dari
        // riwayat terakhir.
        if (isModeLangsung) {
          setListBabak([]);
          setSeriStruktur([]);
          setMatchStruktur([]);
          setSelesaiStruktur([]);
          activeBabak = "";
        }

        // Tetapkan nilai tersimpan ke kartu peserta di SEMUA mode:
        //  • seri / bagan → riwayat dengan babak === babak aktif;
        //  • individual → riwayat terakhir.
        // Tanpa ini kartu selalu tampak "Belum dinilai" meski sudah tersimpan.
        listPeserta.forEach(p => {
          const rw = p.riwayat_penilaian || [];
          let found = null;
          if (activeBabak) {
            found = rw.find(x => x.babak === activeBabak) || null;
          } else if (rw.length > 0) {
            found = rw[rw.length - 1] || null;
          }
          p.penilaian = found;
        });

        // Salin penilaian ke peserta dalam match VS. Peserta dari respons
        // pertandingan adalah objek terpisah (tanpa riwayat_penilaian), sehingga
        // kartu nanti membacanya dari lookup ini — kalau tidak, kartu selalu
        // tampak "Belum dinilai" meski nilai sudah tersimpan.
        const nilaiMap = {};
        listPeserta.forEach(p => { nilaiMap[getPesertaId(p)] = p.penilaian; });
        
        setMatchStruktur(prev => prev.map(m => {
          const tempel = (p) => (p && nilaiMap[getPesertaId(p)]) ? { ...p, penilaian: nilaiMap[getPesertaId(p)] } : p;
          return { ...m, p1: tempel(m.p1), p2: tempel(m.p2) };
        }));

        setSelesaiStruktur(prev => prev.map(m => {
          const tempel = (p) => (p && nilaiMap[getPesertaId(p)]) ? { ...p, penilaian: nilaiMap[getPesertaId(p)] } : p;
          return { ...m, p1: tempel(m.p1), p2: tempel(m.p2) };
        }));

        setPeserta(listPeserta);
        
        setNilaiInput(prev => {
          const inits = {};
          listPeserta.forEach(p => {
            const pId = getPesertaId(p);
            if (prev[pId] && savedPid !== null && pId !== savedPid) {
              inits[pId] = prev[pId];
            } else {
              inits[pId] = {};
              if (p.penilaian?.nilai_per_aspek) {
                p.penilaian.nilai_per_aspek.forEach(na => {
                  inits[pId][na.aspek_id] = na.nilai_raw;
                });
              }
              if (p.penilaian?.bonus) inits[pId].bonus = p.penilaian.bonus;
              if (p.penilaian?.status_khusus) inits[pId].status_khusus = p.penilaian.status_khusus;
              if (p.penilaian?.catatan_tie_break) inits[pId].catatan_tie_break = p.penilaian.catatan_tie_break;
            }
          });
          return inits;
        });
      }
    } catch (e) {
      setError(e.message);
    } finally {
      setMemuat(false);
    }
  }, [api, filterCabang, babak]);

  useEffect(() => { muat(null); }, [muat]);

  const handleChange = (pId, field, val) => {
    setNilaiInput(prev => {
      const next = { ...prev, [pId]: { ...prev[pId], [field]: val } };
      
      // Auto-sync khusus cabang bertanding (memiliki aspek Lawan)
      const a = aspek.find(x => (x._id || x.id) === field);
      const aspLawan = aspek.find(x => x.nama_aspek === "Lawan (Nama/Sekolah)");
      
      if (a && aspLawan) {
        // Cari nama lawan dari peserta ini
        let lawanName = (a.nama_aspek === "Lawan (Nama/Sekolah)") ? val : next[pId]?.[aspLawan._id || aspLawan.id];

        // Saat mengganti/menghapus lawan: bebaskan lawan lama yang ter-link
        // mutual agar bisa dipilih peserta lain.
        if (a.nama_aspek === "Lawan (Nama/Sekolah)") {
          const prevVal = prev[pId]?.[field];
          if (prevVal && prevVal !== val) {
            const prevLawan = peserta.find(p => p.nama_lengkap === prevVal);
            if (prevLawan) {
              const namaSaya = peserta.find(p => getPesertaId(p) === pId)?.nama_lengkap || "";
              const prevId = getPesertaId(prevLawan);
              if (next[prevId]?.[field] === namaSaya) {
                next[prevId] = { ...next[prevId], [field]: "" };
              }
            }
          }
        }

        if (lawanName) {
          const lawanPeserta = peserta.find(p => p.nama_lengkap === lawanName);
          if (lawanPeserta) {
            const lId = getPesertaId(lawanPeserta);
            next[lId] = { ...next[lId] };

            // 1. Sinkronisasi nama lawan (Lawan -> pilih peserta ini otomatis)
            if (a.nama_aspek === "Lawan (Nama/Sekolah)") {
              const currentPeserta = peserta.find(p => getPesertaId(p) === pId);
              if (currentPeserta) {
                next[lId][field] = currentPeserta.nama_lengkap;
              }
            } 
            // 2. Sinkronisasi skor (Game X Peserta -> Game X Lawan di lawan)
            else if (a.nama_aspek.endsWith(" Peserta")) {
              const gameNum = a.nama_aspek.split(" ")[1];
              const targetAspek = aspek.find(x => x.nama_aspek === `Game ${gameNum} Lawan`);
              if (targetAspek) next[lId][targetAspek._id || targetAspek.id] = val;
            }
            // 3. Sinkronisasi skor (Game X Lawan -> Game X Peserta di lawan)
            else if (a.nama_aspek.endsWith(" Lawan")) {
              const gameNum = a.nama_aspek.split(" ")[1];
              const targetAspek = aspek.find(x => x.nama_aspek === `Game ${gameNum} Peserta`);
              if (targetAspek) next[lId][targetAspek._id || targetAspek.id] = val;
            }
          }
        }
      }
      return next;
    });
  };

  // ── Hitung preview total nilai secara live (tanpa harus simpan dulu) ──
  const parseWaktuLokal = (str) => {
    if (typeof str !== "string" || !str.trim()) return 0;
    const parts = String(str).trim().split(":").map(x => {
      const n = parseFloat(x);
      return isFinite(n) ? n : 0;
    });
    let total = 0;
    parts.forEach((v, i) => {
      total += v * Math.pow(60, parts.length - 1 - i);
    });
    return total;
  };

  const formatDetikKeWaktu = (totalDetik) => {
    if (typeof totalDetik !== "number") return "-";
    if (totalDetik < 60) return totalDetik.toFixed(2);
    const m = Math.floor(totalDetik / 60);
    const s = (totalDetik % 60).toFixed(2).padStart(5, '0');
    return `${m}:${s}`;
  };

  const hitungPreviewTotal = (pId) => {
    const raw = nilaiInput[pId] || {};
    let total = 0;
    let allZeroBobot = true;
    const numericValues = [];

    for (const a of aspek) {
      const key = a._id || a.id;
      const val = raw[key];
      if (!val && val !== 0) continue;

      let nilaiNum = 0;
      if (a.tipe_input === "waktu") {
        nilaiNum = parseWaktuLokal(String(val));
      } else if (a.tipe_input === "angka") {
        nilaiNum = parseFloat(val) || 0;
      } else {
        // status_dropdown → tidak dihitung ke total
        continue;
      }

      numericValues.push(nilaiNum);

      if (a.bobot_persen > 0) {
        total += nilaiNum * a.bobot_persen / 100;
        allZeroBobot = false;
      }
    }

    // Untuk cabang dengan SEMUA bobot 0%
    if (allZeroBobot) {
      // Cek apakah ini Bulu Tangkis (ada aspek bernama "Game 1 Peserta")
      const isBuluTangkis = aspek.some(a => a.nama_aspek === "Game 1 Peserta");
      if (isBuluTangkis) {
        // Hitung skor kemenangan: bandingkan Game X Peserta vs Game X Lawan
        let gameWins = 0;
        for (const gameNum of ["1", "2", "3"]) {
          const aspPeserta = aspek.find(a => a.nama_aspek === `Game ${gameNum} Peserta`);
          const aspLawan = aspek.find(a => a.nama_aspek === `Game ${gameNum} Lawan`);
          if (aspPeserta && aspLawan) {
            const skorP = parseFloat(raw[aspPeserta._id || aspPeserta.id] || 0);
            const skorL = parseFloat(raw[aspLawan._id || aspLawan.id] || 0);
            if (skorP > 0 && skorP > skorL) gameWins++;
          }
        }
        total = gameWins;
      } else {
        total = numericValues.reduce((s, v) => s + v, 0);
      }
    }

    // Senam (individual): total = jumlah langsung semua input, tanpa pembobotan
    if (modeLangsung && !allZeroBobot && numericValues.length > 0) {
      total = numericValues.reduce((s, v) => s + v, 0);
    }

    // Tambahkan bonus (Senam)
    total += Number(raw.bonus || 0);
    return total;
  };

  // Computed values for UI
  const totalData = peserta.length;
  const sudahDinilai = peserta.filter(p => p.penilaian && p.penilaian.total_nilai !== undefined && p.penilaian.total_nilai !== null).length;
  const belumDinilai = Math.max(totalData - sudahDinilai, 0);
  const progressPct = totalData > 0 ? Math.round((sudahDinilai / totalData) * 100) : 0;
  const cabangAktif = cabang.find(c => c._id === filterCabang);
  const namaCabangAktif = cabangAktif?.nama_cabang || "Cabang belum dipilih";
  const isWaktuModeGlobal = aspek.some(a => a.tipe_input === "waktu");
  const isBuluTangkisGlobal = aspek.some(a => a.nama_aspek === "Game 1 Peserta");
  const scoreLabel = isWaktuModeGlobal ? "Total Waktu" : isBuluTangkisGlobal ? "Skor Kemenangan" : "Total Nilai";
  const modeLabel = isSeri ? "Sistem Seri" : modeLangsung ? "Penilaian Individual" : "Pertandingan";
  const panelStyle = {
    background: "#fff",
    border: `1px solid ${C.line}`,
    borderRadius: 8,
    boxShadow: "0 10px 30px rgba(15, 74, 138, 0.06)",
  };
  const inputBaseStyle = {
    width: "100%",
    minHeight: 38,
    padding: "9px 11px",
    border: `1px solid ${C.line}`,
    borderRadius: 8,
    background: "#fff",
    color: C.ink,
    fontSize: 13,
    fontFamily: "inherit",
    outline: "none",
  };
  const selectBaseStyle = {
    ...inputBaseStyle,
    cursor: "pointer",
  };

  // Pemenang seri (untuk mode Renang): cari peserta dengan waktu terbaik per heat
  const pemenangSeri = (() => {
    const result = {};
    if (isSeri && seriStruktur.length > 0) {
      seriStruktur.forEach((heat, hi) => {
        const dinilai = heat
          .map(p => ({ p, t: p.penilaian?.total_nilai }))
          .filter(x => x.t !== null && x.t !== undefined);
        if (dinilai.length > 0) {
          const best = dinilai.reduce((a, c) => (c.t < a.t ? c : a));
          result[hi] = best;
        }
      });
    }
    return result;
  })();

  const simpanNilai = async (pId) => {
    if (!pId) {
      alert("ID peserta tidak ditemukan, nilai belum bisa disimpan.");
      return;
    }
    setMenyimpan(pId);
    try {
      const raw = { ...(nilaiInput[pId] || {}) };

      // Status dropdown (Validitas / Status Pertandingan) yang kosong diisi
      // opsi pertama (Valid/Selesai) otomatis agar simpan nilai tidak
      // terblokir hanya karena dropdown belum dipilih.
      for (const a of aspek) {
        if (a.tipe_input === "status_dropdown") {
          const key = (a._id || a.id);
          if (!raw[key] && a.opsi_dropdown && a.opsi_dropdown.length > 0) {
            raw[key] = a.opsi_dropdown[0];
          }
        }
      }

      // Validasi: Pastikan status dropdown (Validitas) sudah terisi
      for (const a of aspek) {
        if (a.tipe_input === "status_dropdown") {
          const dropVal = raw[(a._id || a.id)] || "";
          if (!dropVal) {
            alert(`Harap isi ${a.nama_aspek} terlebih dahulu!`);
            setMenyimpan(null);
            return;
          }
        }
      }

      // Cari aspek bertipe status_dropdown untuk dijadikan status_khusus
      let statusKhusus = raw.status_khusus || "";
      for (const a of aspek) {
        if (a.tipe_input === "status_dropdown") {
          const dropVal = raw[(a._id || a.id)] || "";
          if (dropVal === "Valid" || dropVal === "Selesai" || dropVal === "") {
            statusKhusus = ""; // Reset status khusus jika valid
          } else {
            statusKhusus = dropVal; // DNS, DNF, DQ, WO, RET, dll
          }
        }
      }

      const payload = {
        babak: babak,
        nilai_per_aspek: aspek.map(a => ({
          aspek_id: (a._id || a.id),
          nilai_raw: a.tipe_input === "angka" ? Number(raw[(a._id || a.id)] || 0) : String(raw[(a._id || a.id)] || "")
        })),
        bonus: Number(raw.bonus || 0),
        status_khusus: statusKhusus,
        catatan_tie_break: raw.catatan_tie_break || "",
        catatan: ""
      };
      
      await api(`/juri/penilaian/${pId}`, {
        method: "POST",
        body: JSON.stringify(payload),
        headers: { "Content-Type": "application/json" }
      });
      alert("Nilai berhasil disimpan!");
      muat(pId);
    } catch (e) {
      alert("Gagal: " + e.message);
    } finally {
      setMenyimpan(null);
    }
  };

  const renderInputAspek = (pId, a) => {
    const val = (nilaiInput[pId] || {})[(a._id || a.id)] ?? "";
    if (a.tipe_input === "waktu") {
      return (
        <input type="text" placeholder="mm:ss.ms" value={val} onChange={e => handleChange(pId, (a._id || a.id), e.target.value)} style={inputBaseStyle} />
      );
    }
    if (a.tipe_input === "status_dropdown") {
      return (
        <select value={val} onChange={e => handleChange(pId, (a._id || a.id), e.target.value)} style={selectBaseStyle}>
          <option value="">- Pilih -</option>
          {a.opsi_dropdown?.map(o => <option key={o} value={o}>{o}</option>)}
        </select>
      );
    }
    if (a.tipe_input === "teks") {
      if (a.nama_aspek === "Lawan (Nama/Sekolah)") {
        const aspLawanId = (a._id || a.id);
        const namaSaya = peserta.find(p => getPesertaId(p) === pId)?.nama_lengkap || "";
        // Hanya lawan yang MASIH BEBAS (belum punya pasangan lain) yang boleh
        // dipilih — pasangan mutual (sudah memilih peserta ini) tetap tampil.
        const kandidat = peserta.filter(p => {
          const kandidatId = getPesertaId(p);
          if (kandidatId === pId) return false;
          const lawanP = (nilaiInput[kandidatId] || {})[aspLawanId];
          if (!lawanP) return true;
          return lawanP === namaSaya;
        });
        return (
          <select value={val} onChange={e => handleChange(pId, (a._id || a.id), e.target.value)} style={selectBaseStyle}>
            <option value="">- Pilih Lawan (bebas) -</option>
            {kandidat.map(p => (
              <option key={getPesertaId(p)} value={p.nama_lengkap}>{p.nama_lengkap}</option>
            ))}
          </select>
        );
      }
      return (
        <input type="text" placeholder={a.indikator || "Ketik di sini..."} value={val} onChange={e => handleChange(pId, (a._id || a.id), e.target.value)} style={inputBaseStyle} />
      );
    }
    return (
      <input type="number" step="0.01" value={val} onChange={e => handleChange(pId, (a._id || a.id), e.target.value)} style={inputBaseStyle} />
    );
  };
  const simpanNilaiMatch = async (match) => {
    const idsToSave = [getPesertaId(match.p1), getPesertaId(match.p2)].filter(Boolean);
    if (idsToSave.length === 0) return;
    setMenyimpan("match_" + idsToSave[0]);
    try {
      for (const pId of idsToSave) {
        const raw = { ...(nilaiInput[pId] || {}) };
        for (const a of aspek) {
          if (a.tipe_input === "status_dropdown") {
            const key = (a._id || a.id);
            if (!raw[key] && a.opsi_dropdown && a.opsi_dropdown.length > 0) {
              raw[key] = a.opsi_dropdown[0];
            }
          }
        }
        for (const a of aspek) {
          if (a.tipe_input === "status_dropdown") {
            const dropVal = raw[(a._id || a.id)] || "";
            if (!dropVal) throw new Error(`Harap isi ${a.nama_aspek} untuk semua peserta!`);
          }
        }
        let statusKhusus = raw.status_khusus || "";
        for (const a of aspek) {
          if (a.tipe_input === "status_dropdown") {
            const dropVal = raw[(a._id || a.id)] || "";
            if (dropVal === "Valid" || dropVal === "Selesai" || dropVal === "") {
              statusKhusus = ""; 
            } else {
              statusKhusus = dropVal; 
            }
          }
        }
        const payload = {
          babak: match.babak || babak,
          nilai_per_aspek: aspek.filter(a => !String(a._id || a.id).startsWith("renang-fallback")).map(a => ({
            aspek_id: (a._id || a.id),
            nilai_raw: a.tipe_input === "angka" ? Number(raw[(a._id || a.id)] || 0) : String(raw[(a._id || a.id)] || "")
          })),
          bonus: Number(raw.bonus || 0),
          status_khusus: statusKhusus,
          catatan_tie_break: raw.catatan_tie_break || "",
          catatan: ""
        };
        await api(`/juri/penilaian/${pId}`, {
          method: "POST",
          body: JSON.stringify(payload),
          headers: { "Content-Type": "application/json" }
        });
      }
      alert("Nilai pertandingan berhasil disimpan!");
      muat();
    } catch (e) {
      alert("Gagal: " + e.message);
    } finally {
      setMenyimpan(null);
    }
  };

  // Pindahkan match yang sudah selesai kembali ke daftar bisa-edit dengan
  // nilai tersimpan di-load ulang — juri boleh mengoreksi kesalahan input.
  const mulaiEditSelesai = (m) => {
    const mid = m._id || m.id;
    setSelesaiStruktur(prev => prev.filter(x => (x._id || x.id) !== mid));
    setMatchStruktur(prev => {
      const tanpa = prev.filter(x => (x._id || x.id) !== mid);
      return [m, ...tanpa];
    });
    setNilaiInput(prev => {
      const next = { ...prev };
      [m.p1, m.p2].forEach(p => {
        if (!p) return;
        const id = getPesertaId(p);
        const init = {};
        if (p.penilaian?.nilai_per_aspek) {
          p.penilaian.nilai_per_aspek.forEach(na => { init[na.aspek_id] = na.nilai_raw; });
        }
        if (p.penilaian?.bonus) init.bonus = p.penilaian.bonus;
        if (p.penilaian?.status_khusus) init.status_khusus = p.penilaian.status_khusus;
        if (p.penilaian?.catatan_tie_break) init.catatan_tie_break = p.penilaian.catatan_tie_break;
        next[id] = init;
      });
      return next;
    });
  };

  const renderCardParticipant = (p, rawInput, savedTotal, savedStatus, preview, isPreviewing, hasInput) => {
    const pId = getPesertaId(p);
    const isWaktuMode = aspek.some(a => a.tipe_input === "waktu");
    const isBuluTangkis = aspek.some(a => a.nama_aspek === "Game 1 Peserta");
    const displayNum = (num, isPreview = false) => {
      if (isWaktuMode) return formatDetikKeWaktu(num);
      if (isBuluTangkis) {
        if (isPreview && hasInput) return formatBuluTangkis(p, rawInput, aspek);
        return formatBuluTangkis(p);
      }
      return Number(num || 0).toFixed(2);
    };

    let statusKhusus = "";
    for (const a of aspek) {
      if (a.tipe_input === "status_dropdown") {
        const dropVal = rawInput[(a._id || a.id)] || "";
        if (dropVal && dropVal !== "Valid" && dropVal !== "Selesai") {
          statusKhusus = dropVal;
        }
      }
    }

    const nilaiTampil = statusKhusus
      ? statusKhusus
      : isPreviewing && preview >= 0
        ? displayNum(preview, true)
        : savedTotal !== undefined && savedTotal !== null
          ? displayNum(savedTotal)
          : "-";
    const tone = statusKhusus ? C.tidakValid : isPreviewing ? C.gold : C.navy;
    const schoolName = p.sekolah?.nama_sekolah || p.asal_sekolah || "Sekolah belum tersedia";

    return (
      <div style={{ ...panelStyle, flex: 1, minWidth: 320, overflow: "hidden" }}>
        <div style={{ padding: "16px 18px", borderBottom: `1px solid ${C.line}`, display: "flex", justifyContent: "space-between", gap: 14, alignItems: "flex-start" }}>
          <div style={{ minWidth: 0 }}>
            <div style={{ fontSize: 15.5, fontWeight: 800, color: C.ink, lineHeight: 1.35, overflow: "hidden", textOverflow: "ellipsis" }}>
              {p.nama_lengkap}
            </div>
            <div style={{ fontSize: 12.5, color: C.inkSoft, marginTop: 4, lineHeight: 1.35 }}>
              {schoolName}
            </div>
          </div>
          <span style={{
            flex: "0 0 auto",
            borderRadius: 999,
            padding: "5px 10px",
            fontSize: 11.5,
            fontWeight: 800,
            color: savedTotal !== undefined || savedStatus ? C.valid : C.inkSoft,
            background: savedTotal !== undefined || savedStatus ? C.valid + "14" : "#F8FAFC",
            border: `1px solid ${savedTotal !== undefined || savedStatus ? C.valid + "35" : C.line}`,
          }}>
            {savedTotal !== undefined || savedStatus ? "Tersimpan" : "Belum dinilai"}
          </span>
        </div>

        <div style={{ padding: 18, display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(210px, 1fr))", gap: 14 }}>
          {aspek.map(a => {
            if (a.nama_aspek === "Lawan (Nama/Sekolah)") return null;
            return (
              <label key={a._id || a.id} style={{ display: "flex", flexDirection: "column", gap: 7 }}>
                <span style={{ fontSize: 12.5, color: C.inkSoft, fontWeight: 700, lineHeight: 1.35 }}>
                  {a.nama_aspek}
                  {a.tipe_input === "angka" && a.bobot_persen > 0 ? (
                    <span style={{ marginLeft: 6, color: C.navy, fontWeight: 800 }}>{a.bobot_persen}%</span>
                  ) : null}
                </span>
                {renderInputAspek(pId, a)}
              </label>
            );
          })}
        </div>

        <div style={{ padding: "14px 18px", borderTop: `1px solid ${C.line}`, background: "#F8FAFC", display: "flex", justifyContent: "space-between", alignItems: "center", gap: 12 }}>
          <div>
            <div style={{ fontSize: 11.5, color: C.inkSoft, fontWeight: 800, textTransform: "uppercase" }}>{scoreLabel}</div>
            {isPreviewing && !statusKhusus ? (
              <div style={{ fontSize: 11.5, color: C.gold, fontWeight: 700, marginTop: 3 }}>Preview belum disimpan</div>
            ) : null}
          </div>
          <div style={{ minWidth: 92, textAlign: "right", fontSize: 22, fontWeight: 900, color: tone, letterSpacing: 0 }}>
            {nilaiTampil}
          </div>
        </div>
      </div>
    );
  };

  const renderParticipantEntry = (p, actionLabel = "Simpan Nilai") => {
    const pId = getPesertaId(p);
    const rawInput = nilaiInput[pId] || {};
    const hasInput = Object.keys(rawInput).some(k => rawInput[k] !== "" && rawInput[k] !== undefined);
    const preview = hitungPreviewTotal(pId);
    const savedStatus = p.penilaian?.status_khusus;
    const savedTotal = p.penilaian?.total_nilai;
    const isPreviewing = hasInput && (savedTotal === undefined || Math.abs(preview - savedTotal) > 0.001 || savedStatus);

    return (
      <div key={pId} style={{ display: "flex", flexDirection: "column", gap: 10, opacity: aksesPenilaian ? 1 : 0.55, pointerEvents: aksesPenilaian ? "auto" : "none" }}>
        {renderCardParticipant(p, rawInput, savedTotal, savedStatus, preview, isPreviewing, hasInput)}
        <div style={{ display: "flex", justifyContent: "flex-end" }}>
          <PrimaryButton onClick={() => simpanNilai(pId)} disabled={!aksesPenilaian || menyimpan === pId} style={{ padding: "9px 15px", fontSize: 13, borderRadius: 8 }}>
            {menyimpan === pId ? <Loader2 size={14} className="spin" /> : <CheckCircle2 size={14} />}
            {menyimpan === pId ? "Menyimpan..." : actionLabel}
          </PrimaryButton>
        </div>
      </div>
    );
  };

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 20 }}>
      <div style={{ ...panelStyle, padding: 22 }}>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", flexWrap: "wrap", gap: 18 }}>
          <div style={{ minWidth: 260 }}>
            <div style={{ display: "inline-flex", alignItems: "center", gap: 8, padding: "5px 10px", borderRadius: 999, background: C.navy + "10", color: C.navy, fontSize: 12, fontWeight: 800, marginBottom: 10 }}>
              <ClipboardList size={14} />
              {modeLabel}
            </div>
            <h2 style={{ fontSize: 26, fontWeight: 850, color: C.navyDeep, margin: 0, letterSpacing: 0 }}>Penilaian Juri</h2>
            <p style={{ color: C.inkSoft, fontSize: 14, marginTop: 6, marginBottom: 0 }}>
              {namaCabangAktif}{babak ? ` - ${babak}` : ""}
            </p>
          </div>

          <div style={{ display: "grid", gridTemplateColumns: listBabak.length > 0 ? "minmax(220px, 1fr) minmax(160px, 0.8fr)" : "minmax(260px, 1fr)", gap: 12, alignItems: "end", minWidth: 320 }}>
            <label style={{ display: "flex", flexDirection: "column", gap: 6 }}>
              <span style={{ fontSize: 12, fontWeight: 800, color: C.inkSoft }}>Cabang Olahraga</span>
              <select value={filterCabang} onChange={e => setFilterCabang(e.target.value)} style={selectBaseStyle}>
                {cabang.map(c => <option key={c._id} value={c._id}>{c.nama_cabang}</option>)}
              </select>
            </label>
            {listBabak.length > 0 && (
              <label style={{ display: "flex", flexDirection: "column", gap: 6 }}>
                <span style={{ fontSize: 12, fontWeight: 800, color: C.inkSoft }}>Babak</span>
                <select value={babak} onChange={e => setBabak(e.target.value)} style={selectBaseStyle}>
                  {listBabak.map(b => <option key={b} value={b}>{b}</option>)}
                </select>
              </label>
            )}
          </div>
        </div>

        <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(150px, 1fr))", gap: 12, marginTop: 22 }}>
          {[
            { label: "Peserta Aktif", value: totalData, color: C.navy },
            { label: "Sudah Dinilai", value: sudahDinilai, color: C.valid },
            { label: "Belum Dinilai", value: belumDinilai, color: C.gold },
            { label: "Progress", value: `${progressPct}%`, color: C.navyDeep },
          ].map(item => (
            <div key={item.label} style={{ border: `1px solid ${C.line}`, borderRadius: 8, padding: "14px 16px", background: "#F8FAFC" }}>
              <div style={{ fontSize: 12, color: C.inkSoft, fontWeight: 800 }}>{item.label}</div>
              <div style={{ fontSize: 24, color: item.color, fontWeight: 900, marginTop: 5 }}>{item.value}</div>
            </div>
          ))}
        </div>

        <div style={{ height: 8, background: "#EAF0F6", borderRadius: 999, overflow: "hidden", marginTop: 16 }}>
          <div style={{ width: `${progressPct}%`, height: "100%", background: C.valid, borderRadius: 999, transition: "width 0.25s ease" }} />
        </div>
      </div>
      
      {memuat && <MuatData />}
      {error && <PesanError pesan={error} onCoba={muat} />}
      {!aksesPenilaian && !memuat && (
        <div style={{ padding: "12px 16px", borderRadius: 8, background: C.tidakValid + "18", color: C.tidakValid, fontSize: 14, fontWeight: 600, display: "flex", alignItems: "center", gap: 8 }}>
          <AlertTriangle size={16} /> Penilaian belum dibuka oleh panitia. Seluruh form input nilai dinonaktifkan.
        </div>
      )}
      {!memuat && !error && (
        <div style={{ display: "flex", flexDirection: "column", gap: 24 }}>
          {isSeri ? (
            <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 10 }}>
                <div>
                  <h3 style={{ margin: 0, fontSize: 18, fontWeight: 850, color: C.ink }}>Sistem Seri</h3>
                  <p style={{ margin: "4px 0 0", fontSize: 13, color: C.inkSoft }}>Heat renang dengan urutan peserta dan waktu terbaik.</p>
                </div>
                <span style={{ padding: "6px 11px", borderRadius: 999, background: C.navy + "10", color: C.navy, fontSize: 12, fontWeight: 800 }}>{seriStruktur.length} seri</span>
              </div>
              {seriStruktur.map((heat, hi) => (
                <div key={hi} style={{ ...panelStyle, overflow: "hidden" }}>
                  <div style={{ background: "#F8FAFC", padding: "13px 16px", fontWeight: 800, color: C.navy, display: "flex", justifyContent: "space-between", alignItems: "center", gap: 12, borderBottom: `1px solid ${C.line}` }}>
                    <span>Seri {hi + 1} - {heat.length} Peserta</span>
                    {pemenangSeri[hi] && (
                      <span style={{ display: "inline-flex", alignItems: "center", gap: 6, padding: "5px 10px", borderRadius: 999, background: C.valid + "14", color: C.valid, fontSize: 12, fontWeight: 800 }}>
                        <Trophy size={13} />
                        Pemenang: {pemenangSeri[hi].p.nama_lengkap}
                      </span>
                    )}
                  </div>
                  <div style={{ padding: 16, display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(320px, 1fr))", gap: 16 }}>
                    {heat.map(p => renderParticipantEntry(p, "Simpan Nilai"))}
                  </div>
                </div>
              ))}
              {seriStruktur.length === 0 && (
                <div style={{ ...panelStyle, padding: 28, textAlign: "center", color: C.inkSoft }}>Belum ada seri pada babak ini.</div>
              )}
            </div>
          ) : modeLangsung ? (
            <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 10 }}>
                <div>
                  <h3 style={{ margin: 0, fontSize: 18, fontWeight: 850, color: C.ink }}>Penilaian Individual</h3>
                  <p style={{ margin: "4px 0 0", fontSize: 13, color: C.inkSoft }}>Input nilai peserta untuk ranking berdasarkan {scoreLabel.toLowerCase()}.</p>
                </div>
                <span style={{ padding: "6px 11px", borderRadius: 999, background: C.goldSoft, color: C.gold, fontSize: 12, fontWeight: 800 }}>{peserta.length} peserta</span>
              </div>
              <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(320px, 1fr))", gap: 16 }}>
                {peserta.map(p => renderParticipantEntry(p, "Simpan Nilai"))}
                {peserta.length === 0 && (
                  <div style={{ ...panelStyle, color: C.inkSoft, textAlign: "center", padding: 40, gridColumn: "1 / -1" }}>Belum ada peserta valid di cabang ini.</div>
                )}
              </div>
            </div>
          ) : (
            <>
              {matchStruktur.length === 0 ? (
                <Card style={{ padding: 30, textAlign: "center", color: C.inkSoft }}>
                  {selesaiStruktur.length > 0
                    ? "Semua pertandingan di babak ini sudah selesai dinilai. Hasilnya di bawah."
                    : "Belum ada pertandingan di babak ini."}
                </Card>
              ) : (
                matchStruktur.map((m, mi) => (
                  <Card key={mi} style={{ padding: 20 }}>
                    <div style={{ fontSize: 14, fontWeight: 700, color: C.navyDeep, marginBottom: 16, display: "flex", justifyContent: "space-between" }}>
                      <span>Pertandingan {mi + 1} - {babak}</span>
                      {m.winner && (
                         <span style={{ padding: "4px 12px", borderRadius: 16, background: "#d8efdb", color: "#2f7d32", fontSize: 12, fontWeight: 700 }}>
                           ? Pemenang: {m.winner.nama_lengkap}
                         </span>
                      )}
                    </div>
                    
                    {(!m.p1 || !m.p2) ? (
                      <div style={{ display: "flex", gap: 16, alignItems: "stretch", flexWrap: "wrap" }}>
                         {m.p1 && renderCardParticipant(m.p1, nilaiInput[getPesertaId(m.p1)] || {}, m.p1.penilaian?.total_nilai, m.p1.penilaian?.status_khusus, hitungPreviewTotal(getPesertaId(m.p1)), false, false)}
                         {m.p2 && renderCardParticipant(m.p2, nilaiInput[getPesertaId(m.p2)] || {}, m.p2.penilaian?.total_nilai, m.p2.penilaian?.status_khusus, hitungPreviewTotal(getPesertaId(m.p2)), false, false)}
                         <div style={{ flex: 1, minWidth: 300, background: "#f1f5f9", padding: 24, borderRadius: 12, border: `2px dashed ${C.line}`, display: "flex", flexDirection: "column", justifyContent: "center", alignItems: "center", color: C.inkSoft }}>
                            <div style={{ fontSize: 24, fontWeight: 800, color: "#cbd5e1", marginBottom: 8 }}>--- BYE ---</div>
                            <div style={{ fontSize: 14 }}>Tidak ada lawan, otomatis lanjut</div>
                         </div>
                      </div>
          ) : (
                      <>
                        <div style={{ display: "flex", gap: 16, alignItems: "stretch", flexWrap: "wrap" }}>
                          {(() => {
                             const p1 = m.p1;
                             const p1Id = getPesertaId(p1);
                             const raw1 = nilaiInput[p1Id] || {};
                             const has1 = Object.keys(raw1).some(k => raw1[k] !== "" && raw1[k] !== undefined);
                             const preview1 = hitungPreviewTotal(p1Id);
                             const savedT1 = p1.penilaian?.total_nilai;
                             const savedS1 = p1.penilaian?.status_khusus;
                             const isPreview1 = has1 && (savedT1 === undefined || Math.abs(preview1 - savedT1) > 0.001 || savedS1);
                             
                             return renderCardParticipant(p1, raw1, savedT1, savedS1, preview1, isPreview1, has1);
                          })()}
                          
                          <div style={{ display: "flex", alignItems: "center", justifyContent: "center", padding: "0 16px" }}>
                            <div style={{ fontSize: 16, fontWeight: 800, color: C.navy, background: "#eef4fb", padding: "8px 16px", borderRadius: 20 }}>VS</div>
                          </div>
                          
                          {(() => {
                             const p2 = m.p2;
                             const p2Id = getPesertaId(p2);
                             const raw2 = nilaiInput[p2Id] || {};
                             const has2 = Object.keys(raw2).some(k => raw2[k] !== "" && raw2[k] !== undefined);
                             const preview2 = hitungPreviewTotal(p2Id);
                             const savedT2 = p2.penilaian?.total_nilai;
                             const savedS2 = p2.penilaian?.status_khusus;
                             const isPreview2 = has2 && (savedT2 === undefined || Math.abs(preview2 - savedT2) > 0.001 || savedS2);
                             
                             return renderCardParticipant(p2, raw2, savedT2, savedS2, preview2, isPreview2, has2);
                          })()}
                        </div>
                        <div style={{ marginTop: 24, textAlign: "right" }}>
                           <PrimaryButton onClick={() => simpanNilaiMatch(m)} disabled={menyimpan !== null} style={{ padding: "12px 24px", fontSize: 14 }}>
                             {menyimpan === ("match_" + getPesertaId(m.p1)) ? <Loader2 size={16} className="spin" /> : "Simpan Match"}
                           </PrimaryButton>
                        </div>
                      </>
                    )}
                  </Card>
                ))
              )}
            </>
          )}

          {selesaiStruktur.length > 0 && (
            <div style={{ marginTop: 24 }}>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 12 }}>
                <h3 style={{ margin: 0, fontSize: 15, fontWeight: 800, color: C.ink }}>Pertandingan Selesai</h3>
                <span style={{ padding: "4px 12px", borderRadius: 16, background: "#d8efdb", color: "#2f7d32", fontSize: 12, fontWeight: 700 }}>{selesaiStruktur.length} match selesai</span>
              </div>
              <div style={{ display: "flex", flexDirection: "column", gap: 10 }}>
                {selesaiStruktur.map((m, mi) => (
                  <Card key={"sls_" + mi} style={{ padding: "14px 20px", display: "flex", justifyContent: "space-between", alignItems: "center", gap: 12, flexWrap: "wrap", background: "#fbfdfb" }}>
                    <div style={{ minWidth: 220 }}>
                      <div style={{ fontSize: 13, fontWeight: 700, color: C.ink }}>Pertandingan {mi + 1} - {babak}</div>
                      <div style={{ fontSize: 12, color: C.inkSoft, marginTop: 2 }}>
                        {m.status === "bye" ? "Menang Otomatis (BYE) · lanjut ke babak berikutnya" : "Selesai · pemenang otomatis lanjut ke babak berikutnya"}
                      </div>
                    </div>
                    <div style={{ display: "flex", alignItems: "center", gap: 16, flexWrap: "wrap" }}>
                      {[m.p1, m.p2].map((p, si) => {
                        if (!p) return null;
                        const menang = m.winner && (m.winner._id || m.winner.id) === (p._id || p.id);
                        return (
                          <div key={si} style={{ display: "flex", alignItems: "center", gap: 8 }}>
                            <span style={{ fontSize: 13.5, fontWeight: menang ? 800 : 500, color: menang ? "#2f7d32" : C.ink }}>{p.nama_lengkap || p.nama || "-"}</span>
                            <span style={{ fontSize: 13, fontWeight: 800, color: menang ? "#2f7d32" : C.inkSoft }}>
                              {p.penilaian?.status_khusus || (p.penilaian?.total_nilai !== undefined ? p.penilaian.total_nilai : "-")}
                            </span>
                            {menang && <span style={{ fontSize: 11, fontWeight: 800, color: "#2f7d32", background: "#d8efdb", padding: "2px 8px", borderRadius: 10 }}>MENANG</span>}
                          </div>
                        );
                      })}
                    </div>
                    <button
                      onClick={() => mulaiEditSelesai(m)}
                      style={{ flex: "0 0 auto", display: "inline-flex", alignItems: "center", gap: 6, padding: "7px 14px", borderRadius: 8, border: `1px solid ${C.navy}`, background: "#fff", color: C.navy, fontSize: 12, fontWeight: 700, cursor: "pointer" }}
                      title="Ubah nilai pertandingan yang sudah selesai"
                    >
                      <Pencil size={13} /> Ubah Nilai
                    </button>
                  </Card>
                ))}
              </div>
            </div>
          )}

          {totalData > 0 && (
            <div style={{ padding: 16, borderRadius: 12, background: "#eef8ee", border: "1px solid #c6e6c6", color: "#2f7d32", fontSize: 13, lineHeight: 1.6 }}>
              <strong>Ringkasan Penilaian:</strong> Terisi {sudahDinilai} dari {totalData} peserta · {totalData - sudahDinilai} belum dinilai.
            </div>
          )}
        </div>
      )}
    </div>
  );
}


// ---------------------------------------------------------------------------
// LAYAR: PERHITUNGAN NILAI & RANKING (REDESIGN)
// ---------------------------------------------------------------------------
function PerhitunganNilaiScreen({ api }) {
  const [peserta, setPeserta] = useState([]);
  const [cabang, setCabang] = useState([]);
  const [filterCabang, setFilterCabang] = useState("");
  const [babak, setBabak] = useState("Penyisihan");
  const [memuat, setMemuat] = useState(true);
  const [error, setError] = useState(null);
  const [juaraInfo, setJuaraInfo] = useState(null);

  const muat = useCallback(async () => {
    setMemuat(true); setError(null);
    try {
      const cData = await api("/cabang-lomba");
      const listCabang = extractList(cData);
      setCabang(listCabang);
      
      let aktifCabang = filterCabang;
      if (!aktifCabang && listCabang.length > 0) {
        aktifCabang = listCabang[0]._id;
        setFilterCabang(aktifCabang);
      }

      if (aktifCabang) {
        const rankData = await api(`/admin/perhitungan/${aktifCabang}`);
        setPeserta(rankData.ranking || []);
        setJuaraInfo(rankData.juara || null);
      }
    } catch (e) {
      setError(e.message);
    } finally {
      setMemuat(false);
    }
  }, [api, filterCabang]);

  useEffect(() => { muat(); }, [muat]);

  const getPredikat = (pId, idx) => {
    if (juaraInfo?.juara_1 === pId) return "Juara I";
    if (juaraInfo?.juara_2 === pId) return "Juara II";
    if (juaraInfo?.juara_3 === pId) return "Juara III";
    return "";
  };

  return (
    <div>
      <h2 style={{ fontSize: 24, fontWeight: 700, color: C.navyDeep, marginBottom: 20 }}>Perhitungan & Ranking</h2>
      
      <div style={{ display: "flex", flexWrap: "wrap", alignItems: "center", gap: 12, marginBottom: 24 }}>
        <Card style={{ padding: "8px 16px", display: "flex", alignItems: "center", gap: 8 }}>
          <span style={{ fontSize: 13, fontWeight: 600, color: C.inkSoft }}>Cabang Olahraga:</span>
          <select value={filterCabang} onChange={e => setFilterCabang(e.target.value)} style={{ padding: "6px", border: "none", outline: "none", fontWeight: 700, background: "transparent" }}>
            {cabang.map(c => <option key={c._id} value={c._id}>{c.nama_cabang}</option>)}
          </select>
        </Card>
        
        {cabang.find(c => c._id === filterCabang)?.nama_cabang && (
          <Card style={{ padding: "8px 16px", display: "flex", alignItems: "center", gap: 8 }}>
            <span style={{ fontSize: 13, fontWeight: 600, color: C.inkSoft }}>Babak:</span>
            <select value={babak} onChange={e => setBabak(e.target.value)} style={{ padding: "6px", border: "none", outline: "none", fontWeight: 700, background: "transparent" }}>
              <option value="Penyisihan">Penyisihan</option>
              <option value="64 Besar">64 Besar</option>
              <option value="32 Besar">32 Besar</option>
              <option value="16 Besar">16 Besar</option>
              <option value="Perempat Final">Perempat Final</option>
              <option value="Semifinal">Semifinal</option>
              <option value="Perebutan Juara 3">Perebutan Juara 3</option>
              <option value="Final">Final</option>
            </select>
          </Card>
        )}
      </div>

      <Card style={{ padding: 24 }}>
        {memuat && <MuatData />}
        {error && <PesanError pesan={error} onCoba={muat} />}
        {!memuat && !error && (
          <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 14 }}>
            <thead>
              <tr style={{ borderBottom: `2px solid ${C.line}`, textAlign: "left" }}>
                <th style={{ padding: "12px 8px", color: C.ink }}>Rank</th>
                <th style={{ padding: "12px 8px", color: C.ink }}>Nama Peserta</th>
                <th style={{ padding: "12px 8px", color: C.ink }}>Asal Sekolah</th>
                <th style={{ padding: "12px 8px", color: C.ink }}>
                  {(() => {
                    const selectedCab = cabang.find(c => c._id === filterCabang);
                    if (selectedCab?.nama_cabang === "Bulu Tangkis") return "Skor Kemenangan";
                    return "Total Nilai/Waktu";
                  })()}
                </th>
                <th style={{ padding: "12px 8px", color: C.ink }}>Predikat</th>
              </tr>
            </thead>
            <tbody>
              {peserta.map((p, idx) => {
                const pred = getPredikat(p._id, idx);
                return (
                  <tr key={p._id} style={{ borderBottom: `1px solid ${C.line}`, background: pred ? C.goldSoft + "22" : "transparent" }}>
                    <td style={{ padding: "12px 8px", fontWeight: 700 }}>{p.peringkat}</td>
                    <td style={{ padding: "12px 8px", fontWeight: 600 }}>
                      {p.nama_lengkap}
                      {p.notifikasi_wmp && <div style={{ fontSize: 11, color: C.tidakValid, marginTop: 4 }}>{p.pesan_wmp}</div>}
                    </td>
                    <td style={{ padding: "12px 8px", color: C.inkSoft }}>{p.sekolah?.nama_sekolah}</td>
                    <td style={{ padding: "12px 8px", fontWeight: 700 }}>
                      {(() => {
                        const selectedCab = cabang.find(c => c._id === filterCabang);
                        if (selectedCab?.nama_cabang === "Bulu Tangkis") {
                          return formatBuluTangkis(p);
                        }
                        if (p.penilaian?.total_nilai !== undefined) {
                          return p.penilaian.total_nilai.toFixed(2);
                        }
                        return "-";
                      })()}
                      {p.penilaian?.status_khusus && <span style={{ marginLeft: 6, color: C.tidakValid }}>({p.penilaian.status_khusus})</span>}
                    </td>
                    <td style={{ padding: "12px 8px", color: C.gold, fontWeight: 700, display: "flex", alignItems: "center", gap: 6 }}>
                      {pred && <Trophy size={14} />} {pred}
                    </td>
                  </tr>
                );
              })}
              {peserta.length === 0 && (
                <tr><td colSpan={5} style={{ padding: 24, textAlign: "center", color: C.inkSoft }}>Belum ada data nilai.</td></tr>
              )}
            </tbody>
          </table>
        )}
      </Card>
    </div>
  );
}

// ---------------------------------------------------------------------------
// LAYAR: DOKUMEN (REDESIGN)
// ---------------------------------------------------------------------------
function DokumenScreen({ api, apiBaseUrl, token }) {
  const [cabang, setCabang] = useState([]);
  const [filterCabang, setFilterCabang] = useState("");
  const [memuat, setMemuat] = useState(true);

  useEffect(() => {
    const muat = async () => {
      try {
        const cData = await api("/cabang-lomba");
        const listCabang = extractList(cData);
        setCabang(listCabang);
        if (listCabang.length > 0) setFilterCabang(listCabang[0]._id);
      } catch (e) {} finally { setMemuat(false); }
    };
    muat();
  }, [api]);

  const downloadPDF = (jenis) => {
    if (jenis !== 'sk-juara') {
      if (!filterCabang) return alert("Pilih cabang lomba dulu!");
      window.open(`${apiBaseUrl}/admin/penilaian/cetak/${jenis}?cabang_lomba_id=${filterCabang}&token=${token}`, '_blank');
    } else {
      window.open(`${apiBaseUrl}/admin/penilaian/cetak/${jenis}?token=${token}`, '_blank');
    }
  };

  return (
    <div>
      <h2 style={{ fontSize: 24, fontWeight: 700, color: C.navyDeep, marginBottom: 20 }}>Dokumen (Draft)</h2>
      
      <div style={{ display: "flex", alignItems: "center", gap: 12, marginBottom: 30, background: C.card, padding: 16, borderRadius: 12, border: `1px solid ${C.line}` }}>
        <span style={{ fontSize: 14, fontWeight: 600, color: C.ink }}>Pilih Cabang:</span>
        <select value={filterCabang} onChange={e => setFilterCabang(e.target.value)} style={{ padding: "8px 12px", borderRadius: 8, border: `1px solid ${C.line}`, flex: 1, maxWidth: 300 }}>
          {cabang.map(c => <option key={c._id} value={c._id}>{c.nama_cabang}</option>)}
        </select>
      </div>

      <div style={{ display: "grid", gridTemplateColumns: "repeat(3, 1fr)", gap: 24 }}>
        <Card style={{ padding: 24, textAlign: "center", display: "flex", flexDirection: "column", alignItems: "center" }}>
          <FileText size={48} color={C.navy} style={{ marginBottom: 16 }} />
          <h3 style={{ fontSize: 16, fontWeight: 700, color: C.ink, marginBottom: 8, lineHeight: 1.4 }}>Berita Acara<br/>Pemenang</h3>
          <div style={{ display: "flex", gap: 8, marginBottom: 24 }}>
            <span style={{ background: C.navy, color: "#fff", padding: "4px 8px", borderRadius: 4, fontSize: 11, fontWeight: 700 }}>PDF</span>
          </div>
          <PrimaryButton onClick={() => downloadPDF('ba-verifikasi')} style={{ background: C.valid, width: "100%", justifyContent: "center" }}>
            Download
          </PrimaryButton>
        </Card>

        <Card style={{ padding: 24, textAlign: "center", display: "flex", flexDirection: "column", alignItems: "center" }}>
          <FileText size={48} color={C.navy} style={{ marginBottom: 16 }} />
          <h3 style={{ fontSize: 16, fontWeight: 700, color: C.ink, marginBottom: 8, lineHeight: 1.4 }}>Lampiran<br/>SK Peserta</h3>
          <div style={{ display: "flex", gap: 8, marginBottom: 24 }}>
            <span style={{ background: C.navy, color: "#fff", padding: "4px 8px", borderRadius: 4, fontSize: 11, fontWeight: 700 }}>PDF</span>
          </div>
          <PrimaryButton onClick={() => downloadPDF('sk-peserta')} style={{ background: C.valid, width: "100%", justifyContent: "center" }}>
            Download
          </PrimaryButton>
        </Card>

        <Card style={{ padding: 24, textAlign: "center", display: "flex", flexDirection: "column", alignItems: "center" }}>
          <FileText size={48} color={C.navy} style={{ marginBottom: 16 }} />
          <h3 style={{ fontSize: 16, fontWeight: 700, color: C.ink, marginBottom: 8, lineHeight: 1.4 }}>Lampiran<br/>SK Juara</h3>
          <div style={{ display: "flex", gap: 8, marginBottom: 24 }}>
            <span style={{ background: C.navy, color: "#fff", padding: "4px 8px", borderRadius: 4, fontSize: 11, fontWeight: 700 }}>PDF</span>
          </div>
          <PrimaryButton onClick={() => downloadPDF('sk-juara')} style={{ background: C.valid, width: "100%", justifyContent: "center" }}>
            Download
          </PrimaryButton>
        </Card>
      </div>
    </div>
  );
}

// ---------------------------------------------------------------------------
// LAYAR: PENETAPAN JUARA (REDESIGN)
// ---------------------------------------------------------------------------
function PenetapanJuaraScreen({ api, apiBaseUrl, token, currentUser }) {
  const [peserta, setPeserta] = useState([]);
  const [cabang, setCabang] = useState([]);
  const [filterCabang, setFilterCabang] = useState("");
  const [memuat, setMemuat] = useState(true);
  const [error, setError] = useState(null);
  const [juaraInfo, setJuaraInfo] = useState(null);
  const [podium, setPodium] = useState(null);
  const [waktuMode, setWaktuMode] = useState(false);
  const [menetapkan, setMenetapkan] = useState(false);

  const muat = useCallback(async () => {
    setMemuat(true); setError(null);
    try {
      const cData = await api("/cabang-lomba");
      const listCabang = extractList(cData);
      setCabang(listCabang);
      
      let aktifCabang = filterCabang;
      if (!aktifCabang && listCabang.length > 0) {
        aktifCabang = listCabang[0]._id;
        setFilterCabang(aktifCabang);
      }

      if (aktifCabang) {
        const rankData = await api(`/admin/perhitungan/${aktifCabang}`);
        setPeserta(rankData.ranking || []);
        setJuaraInfo(rankData.juara || null);

        // Podium dari hasil bagan: Juara 1, runner-up, Juara 3 di baris teratas.
        try {
          const [tData, pData, aData] = await Promise.all([
            api(`/juri/pertandingan?cabang_lomba_id=${aktifCabang}&view=bagan`),
            api(`/juri/penilaian?cabang_lomba_id=${aktifCabang}`),
            api(`/juri/aspek-penilaian?cabang_lomba_id=${aktifCabang}`).catch(() => ({ data: [] }))
          ]);
          const matchesList = extractList(tData);
          const pesertaJuriList = extractList(pData);
          const aspekList = extractList(aData);
          const wm = aspekList.some(a => a.tipe_input === "waktu");
          setWaktuMode(wm);
          
          const namaCabangAktif = listCabang.find(c => c._id === aktifCabang)?.nama_cabang || "";
          const isRenang = getCompetitionSchema(namaCabangAktif).mode === "seri";
          
          console.warn("[PenetapanJuara] matches:", matchesList.length, "pesertaJuri:", pesertaJuriList.length, "isRenang:", isRenang);
          console.warn("[PenetapanJuara] babaks:", [...new Set(matchesList.map(m => m.babak))]);
          console.warn("[PenetapanJuara] matches with pemenang:", matchesList.filter(m => m.pemenang).length);
          
          const podiumResult = hitungPodium(matchesList, pesertaJuriList, wm, aspekList, isRenang);
          console.warn("[PenetapanJuara] podiumResult:", podiumResult);
          setPodium(podiumResult);
        } catch (podiumErr) {
          console.error("[PenetapanJuara] Error loading podium:", podiumErr);
          setPodium({ debug: "CATCH ERROR: " + String(podiumErr?.message || podiumErr) });
        }
      }
    } catch (e) {
      setError(e.message);
    } finally {
      setMemuat(false);
    }
  }, [api, filterCabang]);

  useEffect(() => { muat(); }, [muat]);

  const tetapkanJuara = async (pId, peringkat) => {
    try {
      const payload = { cabang_lomba_id: filterCabang };
      if (juaraInfo) {
        if (juaraInfo.juara_1) payload.juara_1 = juaraInfo.juara_1;
        if (juaraInfo.juara_2) payload.juara_2 = juaraInfo.juara_2;
        if (juaraInfo.juara_3) payload.juara_3 = juaraInfo.juara_3;
        if (juaraInfo.harapan_1) payload.harapan_1 = juaraInfo.harapan_1;
        if (juaraInfo.harapan_2) payload.harapan_2 = juaraInfo.harapan_2;
        if (juaraInfo.harapan_3) payload.harapan_3 = juaraInfo.harapan_3;
      }
      if (peringkat.toString().startsWith("harapan")) {
        payload[peringkat] = pId;
      } else {
        payload[`juara_${peringkat}`] = pId;
      }

      await api(`/admin/penilaian/${pId}/juara`, {
        method: "POST",
        body: JSON.stringify(payload),
        headers: { "Content-Type": "application/json" }
      });
      alert(`Juara ${peringkat} ditetapkan!`);
      muat();
    } catch (e) {
      alert("Gagal: " + e.message);
    }
  };

  const hapusJuara = async () => {
    if (!confirm("Batalkan SEMUA status juara di cabang ini?")) return;
    try {
      await api(`/admin/penilaian/${filterCabang}/juara`, { method: "DELETE" });
      muat();
    } catch (e) {
      alert("Gagal: " + e.message);
    }
  };

  // Cabang yang murni ranking (tanpa bagan turnamen sama sekali)
  const checkIsDirectRank = () => {
    const aktifC = cabang.find(c => c._id === filterCabang);
    // Atletik TIDAK termasuk — Atletik menggunakan bagan turnamen
    return aktifC ? ["Senam", "Renang"].includes(aktifC.nama_cabang) : false;
  };

  // Tetapkan Juara 1/2/3 otomatis.
  // Fetch data pertandingan langsung di sini agar tidak bergantung pada state podium.
  const tetapkanOtomatis = async () => {
    let j1, j2, j3;
    let sumber = "";
    let debugLog = [];

    // ====== LANGSUNG AMBIL DATA PERTANDINGAN TANPA hitungPodium ======
    try {
      const isAdminUser = currentUser.role === "admin_provinsi" || currentUser.role === "verifikator" || currentUser.role === "admin_verifikator";
      const pertandinganEndpoint = isAdminUser 
        ? `/admin/pertandingan?cabang_lomba_id=${filterCabang}` 
        : `/juri/pertandingan?cabang_lomba_id=${filterCabang}&view=bagan`;

      const [tData, pData, aData] = await Promise.all([
        api(pertandinganEndpoint),
        api(`/juri/penilaian?cabang_lomba_id=${filterCabang}`),
        api(`/juri/aspek-penilaian?cabang_lomba_id=${filterCabang}`).catch(() => ({ data: [] }))
      ]);
      const matchesList = extractList(tData);
      const pesertaJuriList = extractList(pData);
      const aspekList = extractList(aData);
      const isWaktu = aspekList.some(a => a.tipe_input === "waktu");

      const namaCabangAktif = cabang.find(c => c._id === filterCabang)?.nama_cabang || "";
      const skemaLomba = getCompetitionSchema(namaCabangAktif);
      
      let finalMatchesList = matchesList;
      if (finalMatchesList.length === 0 && skemaLomba.mode === "bagan") {
        debugLog.push("Matches is 0 from DB. Generating skeleton bracket fallback...");
        const rounds = generateBracketSkeleton(pesertaJuriList, isWaktu, [], "auto", []);
        finalMatchesList = rounds.flatMap(r => r.matches.map(m => ({
          babak: r.namaBabak,
          peserta1: m.p1,
          peserta2: m.p2,
          pemenang: m.winner
        })));
        debugLog.push("Skeleton matches generated: " + finalMatchesList.length);
      }

      if (finalMatchesList.length > 0) {
        const gId = (p) => p ? (p._id || p.id) : null;

        const getNilai = (pesertaId, babakNama) => {
          if (!pesertaId) return null;
          const p = pesertaJuriList.find(x => gId(x) === pesertaId);
          if (!p) return null;
          const riwayat = (p.riwayat_penilaian || []);
          let r = riwayat.find(x => x && x.babak === babakNama);
          if (!r && babakNama.toLowerCase().includes("final") && !babakNama.toLowerCase().includes("juara 3")) {
            r = riwayat.find(x => x && x.babak === "Final");
          }
          if (!r && babakNama.toLowerCase().includes("juara 3")) {
            r = riwayat.find(x => x && x.babak === "Perebutan Juara 3");
          }
          if (r && !r.status_khusus) return r.total_nilai;
          return null;
        };

        const getPemenang = (m) => {
          if (m.pemenang) {
            debugLog.push("  DB pemenang " + m.babak + ": " + (m.pemenang.nama_lengkap || gId(m.pemenang)));
            return m.pemenang;
          }
          const p1 = m.peserta1;
          const p2 = m.peserta2;
          if (!p1 || !p2) return null;
          const n1 = getNilai(gId(p1), m.babak);
          const n2 = getNilai(gId(p2), m.babak);
          debugLog.push("  calc " + m.babak + ": " + (p1.nama_lengkap||"?") + "=" + n1 + " vs " + (p2.nama_lengkap||"?") + "=" + n2);
          if (n1 === null || n2 === null || n1 === n2) return null;
          return isWaktu ? (n1 < n2 ? p1 : p2) : (n1 > n2 ? p1 : p2);
        };

        const finalMatch = finalMatchesList.find(m => {
          const b = (m.babak || "").toLowerCase();
          return b.includes("final") && !b.includes("semi") && !b.includes("perempat") && !b.includes("juara 3");
        });

        debugLog.push("Final match: " + (finalMatch ? finalMatch.babak + " [p1=" + (finalMatch.peserta1?.nama_lengkap || "null") + ", p2=" + (finalMatch.peserta2?.nama_lengkap || "null") + "]" : "NOT FOUND"));

        if (finalMatch) {
          const winner = getPemenang(finalMatch);
          if (winner) {
            j1 = winner;
            const p1f = finalMatch.peserta1;
            const p2f = finalMatch.peserta2;
            j2 = (p1f && p2f) ? (gId(p1f) === gId(winner) ? p2f : p1f) : null;
            sumber = "bagan turnamen";
            debugLog.push("=> J1: " + j1.nama_lengkap + ", J2: " + (j2 ? j2.nama_lengkap : "null"));

            const j3Match = finalMatchesList.find(m => (m.babak || "").toLowerCase().includes("juara 3"));
            if (j3Match) {
              debugLog.push("J3 match: " + j3Match.babak);
              const j3Winner = getPemenang(j3Match);
              if (j3Winner) {
                j3 = j3Winner;
                debugLog.push("=> J3: " + j3.nama_lengkap);
              }
            }

            if (!j3) {
              const sfMatches = finalMatchesList.filter(m => (m.babak || "").toLowerCase().includes("semi") && !(m.babak || "").toLowerCase().includes("perempat"));
              if (sfMatches.length === 2) {
                const losers = sfMatches.map(m => {
                  const w = getPemenang(m);
                  if (!w) return null;
                  return (m.peserta1 && gId(m.peserta1) === gId(w)) ? m.peserta2 : m.peserta1;
                }).filter(Boolean);

                if (losers.length === 2) {
                  const l1 = losers[0];
                  const l2 = losers[1];
                  const globalL1 = peserta.find(p => idPeserta(p) === gId(l1));
                  const globalL2 = peserta.find(p => idPeserta(p) === gId(l2));
                  
                  let v1 = getNilai(gId(l1), "Juara 3");
                  if (v1 === null) v1 = globalL1?.penilaian?.total_nilai;
                  let v2 = getNilai(gId(l2), "Juara 3");
                  if (v2 === null) v2 = globalL2?.penilaian?.total_nilai;
                  
                  const ln1 = Number(v1 || 0);
                  const ln2 = Number(v2 || 0);
                  
                  if (isWaktu) {
                    if (ln1 > 0 && (ln2 === 0 || ln1 < ln2)) j3 = l1;
                    else if (ln2 > 0 && (ln1 === 0 || ln2 < ln1)) j3 = l2;
                    else j3 = l1; // Tie fallback
                  } else {
                    j3 = (ln1 > ln2) ? l1 : l2;
                  }
                  
                  debugLog.push("=> J3 (dari SF losers): " + j3.nama_lengkap + " (" + ln1 + " vs " + ln2 + ")");
                }
              }
            }

            // Fallback tangguh: Jika J2 atau J3 masih kosong (karena ada WO/lawan tak ada nilai),
            // ambil dari sisa peserta yang punya nilai berdasarkan ranking.
            if (!j2 || !j3) {
              let scoredPeserta = peserta.filter(p => p.penilaian?.total_nilai != null);
              scoredPeserta.sort((a, b) => {
                const vA = Number(a.penilaian.total_nilai);
                const vB = Number(b.penilaian.total_nilai);
                return isWaktu ? vA - vB : vB - vA;
              });
              
              const assignedIds = [j1, j2, j3].filter(Boolean).map(gId);
              const remaining = scoredPeserta.filter(p => !assignedIds.includes(gId(p)));
              
              if (!j2 && remaining.length > 0) {
                j2 = remaining.shift();
                debugLog.push("=> J2 (fallback sisa ranking): " + j2.nama_lengkap);
              }
              if (!j3 && remaining.length > 0) {
                j3 = remaining.shift();
                debugLog.push("=> J3 (fallback sisa ranking): " + j3.nama_lengkap);
              }
            }
          }
        }
      }
    } catch (e) {
      debugLog.push("ERROR: " + e.message + "\nStack: " + e.stack);
    }

    // Jika bagan berhasil tentukan juara
    if (j1 && j2) {
      alert("INFO BAGAN:\n" + debugLog.join("\n"));
    }

    // Fallback ke ranking jika bagan gagal
    if (!j1 || !j2) {
      if (checkIsDirectRank()) {
        const scoredPeserta = peserta.filter(p => p.penilaian?.total_nilai != null);
        if (scoredPeserta.length < 3) {
          alert("Data peserta yang sudah dinilai kurang dari 3, belum bisa menetapkan otomatis!");
          return;
        }
        j1 = scoredPeserta[0];
        j2 = scoredPeserta[1];
        j3 = scoredPeserta[2];
        sumber = "ranking nilai";
      } else {
        const scoredPeserta = peserta.filter(p => p.penilaian?.total_nilai != null);
        if (scoredPeserta.length >= 3) {
          j1 = scoredPeserta[0];
          j2 = scoredPeserta[1];
          j3 = scoredPeserta[2];
          sumber = "ranking nilai";
          alert("FALLBACK ke ranking!\nDebug:\n" + debugLog.join("\n"));
        } else {
          alert("Bagan belum selesai.\nDebug:\n" + debugLog.join("\n"));
          return;
        }
      }
    }

    if (!j1 || !j2) {
      alert("Minimal Juara 1 dan Juara 2 harus ada untuk penetapan otomatis.");
      return;
    }

    const konfirmasi = "Tetapkan otomatis (sumber: " + sumber + "):\n" +
      "• Juara 1 = " + (j1?.nama_lengkap || "?") + "\n" +
      "• Juara 2 = " + (j2?.nama_lengkap || "?") + "\n" +
      "• Juara 3 = " + (j3?.nama_lengkap || "(belum ada)") +
      "\n\nHarapan 1-3 dikosongkan.";
    if (!confirm(konfirmasi)) return;
    
    setMenetapkan(true);
    try {
      await api(`/admin/penilaian/${idPeserta(j1)}/juara`, {
        method: "POST",
        body: JSON.stringify({
          cabang_lomba_id: filterCabang,
          juara_1: idPeserta(j1),
          juara_2: idPeserta(j2),
          juara_3: j3 ? idPeserta(j3) : "",
          harapan_1: "",
          harapan_2: "",
          harapan_3: ""
        }),
        headers: { "Content-Type": "application/json" }
      });
      alert("Juara otomatis ditetapkan dari " + sumber + "!");
      muat();
    } catch (e) {
      alert("Gagal: " + e.message);
    } finally {
      setMenetapkan(false);
    }
  };

  const isJuara = (pId, peringkat) => {
    if (!juaraInfo) return false;
    if (peringkat.toString().startsWith("harapan")) {
      return juaraInfo[peringkat] === pId;
    }
    return juaraInfo[`juara_${peringkat}`] === pId;
  };

  const getLabelJuara = (pId) => {
    if (!juaraInfo) return null;
    if (juaraInfo.juara_1 === pId) return "JUARA 1";
    if (juaraInfo.juara_2 === pId) return "JUARA 2";
    if (juaraInfo.juara_3 === pId) return "JUARA 3";
    if (juaraInfo.harapan_1 === pId) return "HARAPAN 1";
    if (juaraInfo.harapan_2 === pId) return "HARAPAN 2";
    if (juaraInfo.harapan_3 === pId) return "HARAPAN 3";
    return null;
  };

  // Podium hasil bagan dipin ke baris teratas: Juara 1, runner-up, Juara 3.
  const idPeserta = (p) => (p ? (p._id || p.id) : null);
  const urutanPodium = {};
  if (podium && podium.juara1) urutanPodium[idPeserta(podium.juara1)] = 1;
  if (podium && podium.runnerUp) urutanPodium[idPeserta(podium.runnerUp)] = 2;
  if (podium && podium.juara3) urutanPodium[idPeserta(podium.juara3)] = 3;

  // Gabungkan peserta podium yang tidak ada di ranking list
  const existingIds = new Set(peserta.map(p => idPeserta(p)));
  const tambahan = [];
  if (podium) {
    [podium.juara1, podium.runnerUp, podium.juara3].forEach(pp => {
      if (pp && !existingIds.has(idPeserta(pp))) {
        tambahan.push(pp);
      }
    });
  }
  // Juga tambahkan peserta dari juaraInfo jika belum ada
  if (juaraInfo) {
    const juaraFields = ['juara_1', 'juara_2', 'juara_3', 'harapan_1', 'harapan_2', 'harapan_3'];
    juaraFields.forEach(field => {
      const jId = juaraInfo[field];
      if (jId && !existingIds.has(jId) && !tambahan.find(t => idPeserta(t) === jId)) {
        // Cari di podium dulu
        const fromPodium = podium && [podium.juara1, podium.runnerUp, podium.juara3].find(pp => pp && idPeserta(pp) === jId);
        if (fromPodium) {
          tambahan.push(fromPodium);
        } else {
          // Buat placeholder minimal
          tambahan.push({ _id: jId, nama_lengkap: `Peserta (${jId.substring(0, 6)}...)`, penilaian: {} });
        }
      }
    });
  }

  const pesertaUrut = [...peserta, ...tambahan].sort((a, b) => {
    const getU = (p) => {
      const pid = idPeserta(p);
      if (juaraInfo?.juara_1 === pid) return 1;
      if (juaraInfo?.juara_2 === pid) return 2;
      if (juaraInfo?.juara_3 === pid) return 3;
      if (urutanPodium[pid]) return urutanPodium[pid] + 3; // Shift podium order below confirmed Juara
      return 99;
    };
    return getU(a) - getU(b);
  });
  const labelPodium = (p) => {
    const id = idPeserta(p);
    if (urutanPodium[id] === 1) return "JUARA 1";
    if (urutanPodium[id] === 2) return "RUNNER-UP";
    if (urutanPodium[id] === 3) return "JUARA 3";
    return null;
  };

  const formatDetikKeWaktu = (totalDetik) => {
    if (typeof totalDetik !== "number") return "-";
    if (totalDetik < 60) return totalDetik.toFixed(2);
    const m = Math.floor(totalDetik / 60);
    const s = (totalDetik % 60).toFixed(2).padStart(5, '0');
    return `${m}:${s}`;
  };

  return (
    <div>
      <h2 style={{ fontSize: 24, fontWeight: 700, color: C.navyDeep, marginBottom: 20 }}>Penetapan Juara (Manual Override)</h2>
      
      <Card style={{ padding: 24 }}>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 24 }}>
          <div style={{ display: "flex", alignItems: "center", gap: 12 }}>
            <span style={{ fontSize: 14, fontWeight: 600, color: C.ink }}>Cabang Olahraga:</span>
            <select value={filterCabang} onChange={e => setFilterCabang(e.target.value)} style={{ padding: "8px 12px", borderRadius: 8, border: `1px solid ${C.line}` }}>
              {cabang.map(c => <option key={c._id} value={c._id}>{c.nama_cabang}</option>)}
            </select>
          </div>
          <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
            <PrimaryButton
              onClick={tetapkanOtomatis}
              disabled={menetapkan || (
                (podium && podium.juara1 && podium.runnerUp) ? false :
                checkIsDirectRank() ? peserta.filter(p => p.penilaian?.total_nilai != null).length < 3 :
                peserta.filter(p => p.penilaian?.total_nilai != null).length >= 3 ? false :
                true
              )}
              style={{ padding: "6px 14px", fontSize: 13, background: menetapkan ? "#D1D5DB" : "#C9962C", color: "#fff" }}
            >
              <Trophy size={14}/> {menetapkan ? "Menyimpan..." : "Tetapkan Otomatis dari Pertandingan"}
            </PrimaryButton>
            {juaraInfo && (
              <GhostButton onClick={hapusJuara} style={{ color: C.tidakValid, borderColor: C.tidakValid, padding: "6px 12px", fontSize: 13 }}>
                <X size={14}/> Batalkan Semua Juara
              </GhostButton>
            )}
          </div>
        </div>

        {memuat && <MuatData />}
        {error && <PesanError pesan={error} onCoba={muat} />}
        {!memuat && !error && (
          <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 14 }}>
            <thead>
              <tr style={{ borderBottom: `2px solid ${C.line}`, textAlign: "left" }}>
                <th style={{ padding: "12px 8px", color: C.ink }}>Rank Sistem</th>
                <th style={{ padding: "12px 8px", color: C.ink }}>Nama Peserta</th>
                <th style={{ padding: "12px 8px", color: C.ink }}>Total Nilai/Waktu</th>
                <th style={{ padding: "12px 8px", color: C.ink }}>Aksi Penetapan</th>
              </tr>
            </thead>
            <tbody>
              {pesertaUrut.map((p, idx) => {
                const badgeJuara = getLabelJuara(p._id) || labelPodium(p);
                const barisPodium = urutanPodium[idPeserta(p)];
                return (
                  <tr key={p._id} style={{ borderBottom: `1px solid ${C.line}`, background: badgeJuara ? C.goldSoft + "22" : "transparent" }}>
                    <td style={{ padding: "12px 8px", fontWeight: 700 }}>{idx + 1}</td>
                    <td style={{ padding: "12px 8px", fontWeight: 600 }}>
                      {p.nama_lengkap}
                      {badgeJuara && <div style={{ fontSize: 12, color: barisPodium ? "#C9962C" : C.valid, fontWeight: 700, marginTop: 4 }}><Trophy size={12}/> {badgeJuara}</div>}
                    </td>
                    <td style={{ padding: "12px 8px", fontWeight: 700 }}>
                      {p.penilaian?.total_nilai != null ? (waktuMode ? formatDetikKeWaktu(p.penilaian.total_nilai) : Number(p.penilaian.total_nilai).toFixed(2)) : "-"}
                    </td>
                    <td style={{ padding: "12px 8px", display: "flex", gap: 6, flexWrap: "wrap", maxWidth: 280 }}>
                      <PrimaryButton onClick={() => tetapkanJuara(p._id, 1)} disabled={isJuara(p._id, 1)} style={{ padding: "4px 8px", fontSize: 10, background: isJuara(p._id, 1) ? "#FFD700" : "#E5E7EB", color: isJuara(p._id, 1) ? "#000" : "#374151", border: isJuara(p._id, 1) ? "none" : `1px solid #D1D5DB` }}>{isJuara(p._id, 1) ? "✔ Juara I" : "Set J1"}</PrimaryButton>
                      <PrimaryButton onClick={() => tetapkanJuara(p._id, 2)} disabled={isJuara(p._id, 2)} style={{ padding: "4px 8px", fontSize: 10, background: isJuara(p._id, 2) ? "#C0C0C0" : "#E5E7EB", color: isJuara(p._id, 2) ? "#000" : "#374151", border: isJuara(p._id, 2) ? "none" : `1px solid #D1D5DB` }}>{isJuara(p._id, 2) ? "✔ Juara II" : "Set J2"}</PrimaryButton>
                      <PrimaryButton onClick={() => tetapkanJuara(p._id, 3)} disabled={isJuara(p._id, 3)} style={{ padding: "4px 8px", fontSize: 10, background: isJuara(p._id, 3) ? "#CD7F32" : "#E5E7EB", color: isJuara(p._id, 3) ? "#fff" : "#374151", border: isJuara(p._id, 3) ? "none" : `1px solid #D1D5DB` }}>{isJuara(p._id, 3) ? "✔ Juara III" : "Set J3"}</PrimaryButton>
                      <PrimaryButton onClick={() => tetapkanJuara(p._id, 'harapan_1')} disabled={isJuara(p._id, 'harapan_1')} style={{ padding: "4px 8px", fontSize: 10, background: isJuara(p._id, 'harapan_1') ? C.navy : "#E5E7EB", color: isJuara(p._id, 'harapan_1') ? "#fff" : "#374151", border: isJuara(p._id, 'harapan_1') ? "none" : `1px solid #D1D5DB` }}>{isJuara(p._id, 'harapan_1') ? "✔ HRP I" : "Set HRP 1"}</PrimaryButton>
                      <PrimaryButton onClick={() => tetapkanJuara(p._id, 'harapan_2')} disabled={isJuara(p._id, 'harapan_2')} style={{ padding: "4px 8px", fontSize: 10, background: isJuara(p._id, 'harapan_2') ? C.navy : "#E5E7EB", color: isJuara(p._id, 'harapan_2') ? "#fff" : "#374151", border: isJuara(p._id, 'harapan_2') ? "none" : `1px solid #D1D5DB` }}>{isJuara(p._id, 'harapan_2') ? "✔ HRP II" : "Set HRP 2"}</PrimaryButton>
                      <PrimaryButton onClick={() => tetapkanJuara(p._id, 'harapan_3')} disabled={isJuara(p._id, 'harapan_3')} style={{ padding: "4px 8px", fontSize: 10, background: isJuara(p._id, 'harapan_3') ? C.navy : "#E5E7EB", color: isJuara(p._id, 'harapan_3') ? "#fff" : "#374151", border: isJuara(p._id, 'harapan_3') ? "none" : `1px solid #D1D5DB` }}>{isJuara(p._id, 'harapan_3') ? "✔ HRP III" : "Set HRP 3"}</PrimaryButton>
                    </td>
                  </tr>
                );
              })}
              {peserta.length === 0 && (
                <tr><td colSpan={4} style={{ padding: 24, textAlign: "center", color: C.inkSoft }}>Belum ada data nilai.</td></tr>
              )}
            </tbody>
          </table>
        )}
      </Card>
    </div>
  );
}

// ---------------------------------------------------------------------------
// APLIKASI UTAMA
// ---------------------------------------------------------------------------
const spinCss = `
  .spin { animation: sec-o2sn-spin 0.8s linear infinite; }
  @keyframes sec-o2sn-spin { from { transform: rotate(0deg); } to { transform: rotate(360deg); } }
`;

class ErrorBoundary extends React.Component {
  constructor(props) {
    super(props);
    this.state = { error: null };
  }
  static getDerivedStateFromError(error) {
    return { error };
  }
  componentDidCatch(error, info) {
    console.error("ErrorBoundary menangkap error:", error, info);
  }
  render() {
    if (this.state.error) {
      return (
        <div style={{ padding: 24, borderRadius: 10, background: "#FDF3F3", border: "1px solid #F5C6C6", color: "#B91C1C", fontSize: 13, fontFamily: "'Segoe UI', system-ui, sans-serif" }}>
          <div style={{ fontWeight: 800, fontSize: 15, marginBottom: 8 }}>Terjadi error saat menampilkan halaman</div>
          <div style={{ whiteSpace: "pre-wrap", wordBreak: "break-word" }}>{String(this.state.error && (this.state.error.stack || this.state.error.message) || this.state.error)}</div>
          <div style={{ display: "flex", gap: 8, marginTop: 12, flexWrap: "wrap" }}>
            <button onClick={() => this.setState({ error: null })} style={{ padding: "8px 16px", borderRadius: 8, border: "none", background: "#B91C1C", color: "#fff", fontWeight: 700, cursor: "pointer" }}>Coba lagi</button>
            <button
              onClick={() => {
                localStorage.removeItem("sec_o2sn_token");
                localStorage.removeItem("sec_o2sn_user");
                localStorage.removeItem("sec_o2sn_api_base_url");
                window.location.reload();
              }}
              style={{ padding: "8px 16px", borderRadius: 8, border: "1px solid #B91C1C", background: "#fff", color: "#B91C1C", fontWeight: 700, cursor: "pointer" }}
            >
              Reset Sesi &amp; Muat Ulang
            </button>
          </div>
        </div>
      );
    }
    return this.props.children;
  }
}

export default function App() {
  return (
    <ErrorBoundary>
      <AppContent />
    </ErrorBoundary>
  );
}

function AppContent() {
  const [apiBaseUrl, setApiBaseUrl] = useState(() => {
    if (import.meta.env.VITE_API_BASE_URL) {
      localStorage.setItem("sec_o2sn_api_base_url", DEFAULT_API_BASE_URL);
      return DEFAULT_API_BASE_URL;
    }
    const saved = localStorage.getItem("sec_o2sn_api_base_url");
    if (saved && (saved.includes("116.212.74.67") || saved.includes("sec-o2sn.online"))) {
      localStorage.setItem("sec_o2sn_api_base_url", DEFAULT_API_BASE_URL);
      return DEFAULT_API_BASE_URL;
    }
    return saved || DEFAULT_API_BASE_URL;
  });
  const [token, setToken] = useState(() => localStorage.getItem("sec_o2sn_token"));
  const [currentUser, setCurrentUser] = useState(() => {
    try {
      const saved = localStorage.getItem("sec_o2sn_user");
      const parsed = saved ? JSON.parse(saved) : null;
      return parsed && typeof parsed === "object" && parsed.role ? parsed : null;
    } catch { return null; }
  });
  const [halaman, setHalaman] = useState("dashboard");

  // Sinkronkan perubahan state ke localStorage
  useEffect(() => {
    if (token) localStorage.setItem("sec_o2sn_token", token);
    else localStorage.removeItem("sec_o2sn_token");
  }, [token]);

  useEffect(() => {
    if (currentUser) localStorage.setItem("sec_o2sn_user", JSON.stringify(currentUser));
    else localStorage.removeItem("sec_o2sn_user");
  }, [currentUser]);

  useEffect(() => {
    if (apiBaseUrl) localStorage.setItem("sec_o2sn_api_base_url", apiBaseUrl);
  }, [apiBaseUrl]);

  // Auto redirect ke halaman penilaian untuk role juri
  useEffect(() => {
    if (currentUser?.role === "juri" && halaman === "dashboard") setHalaman("penilaian");
  }, [currentUser?.role, halaman]);

  const handleUnauthorized = useCallback(() => {
    setToken(null);
    setCurrentUser(null);
    localStorage.removeItem("sec_o2sn_token");
    localStorage.removeItem("sec_o2sn_user");
  }, []);

  const api = useApi(apiBaseUrl, token, handleUnauthorized);

  if (!currentUser) {
    return (
      <>
        <style>{spinCss}</style>
        <LoginScreen
          apiBaseUrl={apiBaseUrl}
          onApiBaseUrlChange={setApiBaseUrl}
          onMasuk={({ user, token: t }) => { setCurrentUser(user); setToken(t); }}
        />
      </>
    );
  }

  const menuOperator = [
    { key: "dashboard", label: "Dashboard", icon: LayoutDashboard },
    { key: "pendaftaran", label: "Data Peserta", icon: Database },
    { key: "informasi", label: "Informasi", icon: Newspaper },
    { key: "profil", label: "Profil", icon: UserCircle2 },
  ];
  const menuAdmin = [
    { key: "dashboard", label: "Dashboard", icon: LayoutDashboard },
    { key: "pendaftaran", label: "Data Peserta", icon: Database },
    { key: "verifikasi", label: "Verifikasi Otomatis", icon: SearchCheck },
    { key: "riwayat_prestasi", label: "Riwayat Prestasi", icon: ListOrdered },
    { key: "penilaian", label: "Penilaian Juri", icon: ClipboardList },
    { key: "bagan_turnamen", label: "Bagan Turnamen", icon: GitMerge },
    { key: "perhitungan_nilai", label: "Perhitungan Nilai", icon: BarChartIcon },
    { key: "penetapan_juara", label: "Penetapan Juara", icon: Trophy },
    { key: "dokumen", label: "Dokumen (Draft)", icon: FileText },
    { key: "laporan", label: "Laporan", icon: PieChartIcon },
    { key: "informasi", label: "Informasi", icon: Newspaper },
    { key: "pengaturan", label: "Pengaturan", icon: Settings },
    { key: "profil", label: "Profil", icon: UserCircle2 },
  ];
  const menuJuri = [
    { key: "penilaian", label: "Penilaian Lomba", icon: ClipboardList },
    { key: "bagan_turnamen", label: "Bagan Turnamen", icon: GitMerge },
    { key: "profil", label: "Profil", icon: UserCircle2 },
  ];

  // Backend roles: admin_provinsi, verifikator, sekolah, juri
  const isAdmin = currentUser.role === "admin_provinsi" || currentUser.role === "verifikator" || currentUser.role === "admin_verifikator";
  let menu = menuOperator;
  if (isAdmin) menu = menuAdmin;
  if (currentUser.role === "juri") {
    menu = menuJuri;
  }

  return (
    <div className="app-container" style={{ background: C.paper, fontFamily: "'Segoe UI', system-ui, sans-serif", color: C.ink }}>
      <style>{spinCss}</style>
      <aside className="app-sidebar" style={{ background: C.navyDeep, color: "#fff", padding: "22px 16px" }}>
        <div style={{ display: "flex", alignItems: "center", gap: 8, padding: "0 8px 24px" }}>
          <Medal size={22} color={C.gold} />
          <span style={{ fontWeight: 700, fontSize: 15 }}>SEC-O2SN</span>
        </div>
        <nav style={{ display: "flex", flexDirection: "column", gap: 4 }}>
          {menu.map((m) => {
            const Icon = m.icon;
            const aktif = halaman === m.key;
            return (
              <button
                key={m.key}
                onClick={() => setHalaman(m.key)}
                style={{
                  display: "flex", alignItems: "center", gap: 10, padding: "10px 12px", borderRadius: 8, border: "none",
                  background: aktif ? "rgba(201,150,44,0.18)" : "transparent",
                  color: aktif ? C.gold : "#C4CBDA", fontWeight: aktif ? 700 : 500, fontSize: 14, cursor: "pointer", textAlign: "left",
                }}
              >
                <Icon size={17} />
                {m.label}
              </button>
            );
          })}
        </nav>
        <div className="sidebar-footer" style={{ marginTop: "auto", paddingTop: 20, borderTop: "1px solid rgba(255,255,255,0.1)" }}>
          <div style={{ fontSize: 12.5, color: "#8FA0BF" }}>Masuk sebagai</div>
          <div style={{ fontSize: 13.5, fontWeight: 600, marginTop: 2 }}>{currentUser.nama}</div>
        </div>
      </aside>

      <main className="app-main">
        <ErrorBoundary key={halaman}>
          {halaman === "dashboard" && <DashboardScreen api={api} />}
          {halaman === "pendaftaran" && <PendaftaranScreen api={api} currentUser={currentUser} />}
          {halaman === "verifikasi" && <VerifikasiScreen api={api} />}
          {halaman === "riwayat_prestasi" && <RiwayatPrestasiScreen api={api} />}
          {halaman === "penilaian" && <PenilaianJuriScreen api={api} />}
          {halaman === "bagan_turnamen" && <BaganTurnamenScreen api={api} role={currentUser.role} />}
          {halaman === "perhitungan_nilai" && <PerhitunganNilaiScreen api={api} />}
          {halaman === "penetapan_juara" && <PenetapanJuaraScreen api={api} apiBaseUrl={apiBaseUrl} token={token} currentUser={currentUser} />}
          {halaman === "dokumen" && <DokumenScreen api={api} apiBaseUrl={apiBaseUrl} token={token} />}
          {halaman === "laporan" && <LaporanScreen apiBaseUrl={apiBaseUrl} token={token} />}
          {halaman === "pengaturan" && <PengaturanScreen api={api} />}
          {halaman === "informasi" && <InformasiScreen api={api} currentUser={currentUser} apiBaseUrl={apiBaseUrl} />}
          {halaman === "profil" && (
            <ProfilScreen api={api} apiBaseUrl={apiBaseUrl} currentUser={currentUser} setCurrentUser={setCurrentUser} onLogout={() => { setCurrentUser(null); setToken(null); }} />
          )}
        </ErrorBoundary>
      </main>
    </div>
  );
}

// ---------------------------------------------------------------------------
// HELPER: Deterministic Bracket Generation
// ---------------------------------------------------------------------------
// generateBracketSkeleton — bagan fallback (pra-generate) dengan FORMAT
// PANGKAT-2 PENUH, sama dengan backend:
//   • total_slot = 2^ceil(log2 N); tiap babak PERSIS setengah babak
//     sebelumnya ([32,16,8,4,2,1] pertandingan).
//   • Nama babak = jumlah peserta YANG BERTANDING di babak itu (slot):
//     64 slot → "64 Besar", dst. Tidak ada "Penyisihan" buatan.
//   • Slot kosong = BYE = 1 peserta yang LANGSUNG maju. SeedOrder menyebar
//     peserta sehingga BYE selalu berpasangan dengan peserta asli.
const generateBracketSkeleton = (peserta, waktuMode = false, byeIdsRemoved = [], skema = "auto", pertandinganDB = []) => {
  if (!peserta || peserta.length === 0) return [];

  const getBabakName = (matchCount) => {
    if (matchCount === 1) return "Final";
    if (matchCount === 2) return "Semifinal";
    if (matchCount === 4) return "Perempat Final";
    if (matchCount === 8) return "16 Besar";
    if (matchCount === 16) return "32 Besar";
    if (matchCount === 32) return "64 Besar";
    if (matchCount >= 64) return `${matchCount * 2} Besar`;
    return "Penyisihan";
  };

  const nextPow2 = (n) => { let p = 1; while (p < n) p *= 2; return p; };

  // Urutan benih standar power-of-2: unggulan tersebar DAN slot BYE (posisi
  // seed n+1..P) selalu berpasangan dengan peserta asli — tidak ada
  // pertandingan kosong di babak pertama.
  const seedOrder = (power) => {
    let order = [1, 2];
    for (let c = 4; c <= power; c *= 2) {
      const next = [];
      for (const s of order) next.push(s, c + 1 - s);
      order = next;
    }
    return order;
  };

  // Urutkan default (abjad) sebagai dasar seed/urutan yang stabil
  const sorted = [...peserta].sort((a, b) => (a.nama_lengkap || "").localeCompare(b.nama_lengkap || ""));
  const N = sorted.length;
  const getId = (p) => p?._id || p?.id;

  const makeMatch = (p1 = null, p2 = null, extra = {}) => ({
    p1,
    p2,
    s1: 0,
    s2: 0,
    winner: null,
    status_khusus: "",
    isBye: !!((p1 && !p2) || (!p1 && p2)),
    ...extra,
  });

  // ── Struktur babak: pangkat-2 penuh ───────────────────────────────────────
  // Nama babak = jumlah peserta bertanding (slot) di babak itu:
  // 64 → "64 Besar", 32 → "32 Besar", 16 → "16 Besar", 8 → "Perempat Final",
  // 4 → "Semifinal", 2 → "Final". Jumlah pertandingan = slot/2.
  const totalSlot = Math.max(2, nextPow2(N));
  const sizes = [];
  for (let m = totalSlot / 2; m >= 1; m /= 2) sizes.push(m);
  const babakNames = sizes.map(getBabakName);

  const rounds = sizes.map((size, i) => ({
    namaBabak: babakNames[i],
    matches: Array.from({ length: size }, () => makeMatch()),
  }));

  // Babak pertama: isi sesuai urutan seed. Slot tanpa peserta asli = BYE
  // (lawan langsung maju). Dengan distribusi SeedOrder, tidak ada
  // pertandingan kosong (BYE < setengah slot selalu berpasangan dengan asli).
  const order = seedOrder(totalSlot);
  const firstMatches = rounds[0].matches;
  for (let i = 0; i < firstMatches.length; i++) {
    const s1 = order[2 * i], s2 = order[2 * i + 1];
    firstMatches[i] = makeMatch(
      s1 <= N ? sorted[s1 - 1] : null,
      s2 <= N ? sorted[s2 - 1] : null
    );
  }

  // Skema "Langsung Final": semua peserta langsung bertanding dalam 1 babak
  // (semua pertandingan sekaligus), pemenang tiap pertandingan = yang sudah
  // dinilai oleh juri.
  if (skema === "final_langsung") {
    return [{ namaBabak: "Final", matches: firstMatches }];
  }

  const cariRiwayat = (p, namaBabak) =>
    (p?.riwayat_penilaian || []).find((x) => x && x.babak === namaBabak) || null;

  const nilaiAspek = (r, namaAspek) =>
    Number((r?.nilai_per_aspek || []).find((na) => na && na.nama_aspek === namaAspek)?.nilai_raw || 0);

  // ── Tentukan pemenang tiap match dari riwayat penilaian & propagasi ───────
  // Babak berikutnya terisi persis lewat pemetaan: match n & n+1 → match
  // ceil(n/2) babak berikutnya (slot A = n ganjil, slot B = n genap).
  for (let rIdx = 0; rIdx < rounds.length; rIdx++) {
    const babak = rounds[rIdx];

    babak.matches.forEach((m, mIdx) => {
      if (!m.p1 && !m.p2) return;

      const r1 = cariRiwayat(m.p1, babak.namaBabak);
      const r2 = cariRiwayat(m.p2, babak.namaBabak);

      for (const r of [r1, r2]) {
        if (r?.status_khusus && !["Valid", "Selesai", ""].includes(r.status_khusus)) {
          m.status_khusus = r.status_khusus;
        }
      }

      const p1Dinilai = r1 && r1.total_nilai !== undefined && r1.total_nilai !== null;
      const p2Dinilai = r2 && r2.total_nilai !== undefined && r2.total_nilai !== null;

      if (m.p1 && !m.p2) {
        // Peserta tanpa lawan = otomatis Bye, langsung lanjut
        m.isBye = true;
        m.status = m.status || "bye";
        m.winner = m.p1;
        m.s1 = "Bye"; m.s2 = "-";
      } else if (!m.p1 && m.p2) {
        // Peserta tanpa lawan = otomatis Bye, langsung lanjut
        m.isBye = true;
        m.status = m.status || "bye";
        m.winner = m.p2;
        m.s2 = "Bye"; m.s1 = "-";
      } else if (m.p1 && m.p2) {
        const isGameCabang =
          (r1 && r1.nilai_per_aspek?.some((na) => na && na.nama_aspek?.startsWith("Game "))) ||
          (r2 && r2.nilai_per_aspek?.some((na) => na && na.nama_aspek?.startsWith("Game ")));

        if (isGameCabang) {
          // Head-to-head: bandingkan skor tiap game antara kedua peserta
          // yang benar-benar bertanding di match ini (bukan dari barisnya sendiri).
          // Hanya dihitung bila KEDUA peserta sudah dinilai pada game tsb —
          // lawan yang belum dinilai tidak boleh dianggap kalah.
          if (r1 || r2) {
            let skor1 = 0, skor2 = 0;
            for (const num of ["1", "2", "3"]) {
              const a = nilaiAspek(r1, `Game ${num} Peserta`);
              const b = nilaiAspek(r2, `Game ${num} Peserta`);
              if (a > 0 && b > 0) {
                if (a > b) skor1++;
                else if (b > a) skor2++;
              }
            }
            m.s1 = skor1;
            m.s2 = skor2;
            if (skor1 > skor2) m.winner = m.p1;
            else if (skor2 > skor1) m.winner = m.p2;
          }
        } else {
          // Cabang non-tanding: bandingkan total nilai/waktu yang tersimpan.
          // Hanya tampilkan skor bila ada riwayat penilaian untuk babak ini.
          if (p1Dinilai || p2Dinilai) {
            m.s1 = p1Dinilai ? Number(r1.total_nilai) : null;
            m.s2 = p2Dinilai ? Number(r2.total_nilai) : null;
            if (p1Dinilai && p2Dinilai) {
              const v1 = Number(r1.total_nilai);
              const v2 = Number(r2.total_nilai);
              if (waktuMode) {
                if (v1 > 0 && (v2 === 0 || v1 < v2)) m.winner = m.p1;
                else if (v2 > 0 && (v1 === 0 || v2 < v1)) m.winner = m.p2;
              } else {
                if (v1 > v2) m.winner = m.p1;
                else if (v2 > v1) m.winner = m.p2;
              }
            } else if (p1Dinilai) {
              m.winner = m.p1;
            } else if (p2Dinilai) {
              m.winner = m.p2;
            }
          }
        }
      }

      if (m.winner && rIdx + 1 < rounds.length) {
        const nextRound = rounds[rIdx + 1];
        if (nextRound && nextRound.matches && nextRound.matches.length) {
          const nextMatchIdx = Math.min(Math.floor(mIdx / 2), nextRound.matches.length - 1);
          const isPlayer1 = mIdx % 2 === 0;
          const target = nextRound.matches[nextMatchIdx];
          if (target && (isPlayer1 ? !target.p1 : !target.p2)) {
            if (isPlayer1) target.p1 = m.winner;
            else target.p2 = m.winner;
          } else if (target && isPlayer1 && !target.p2) {
            target.p2 = m.winner;
          } else if (target && !target.p1) {
            target.p1 = m.winner;
          }
        }
      }
    });
  }

  // ── ISI KUOTA BABAK LANJUTAN ────────────────────────────────────────────
  // Slot yang masih kosong di babak lanjutan diisi otomatis dengan PREDIKSI
  // pemenang tiap pertandingan babak sebelumnya (peserta terbaik yang masih
  // aktif) — dipropagasikan persis seperti alur pemenang asli, sehingga:
  //   • Semifinal selalu menampilkan 4 peserta, Final selalu 2 peserta
  //   • peserta di tiap babak adalah peserta yang benar-benar naik dari
  //     babak sebelumnya (tidak ada pasangan yang diulang di babak lain)


  return rounds;
};


// ---------------------------------------------------------------------------
// BABAK SISTEM SERI RENANG
// 1 pertandingan = langsung 8 peserta (seri/heat), pemenang tiap seri
// (waktu terbaik) lanjut ke babak berikutnya sampai tersisa 1 seri (Final).
// ---------------------------------------------------------------------------


// ---------------------------------------------------------------------------
// LAYAR: BAGAN TURNAMEN (BRACKET)
// ---------------------------------------------------------------------------
function BaganTurnamenScreen({ api, role }) {
  const [cabang, setCabang] = useState([]);
  const [filterCabang, setFilterCabang] = useState("");
  const [memuat, setMemuat] = useState(true);
  const [error, setError] = useState(null);
  const [peserta, setPeserta] = useState([]);
  const [aspek, setAspek] = useState([]);
  const [pertandingan, setPertandingan] = useState([]);
  const [seedMode, setSeedMode] = useState("abjad");
  const [mengenerate, setMengenerate] = useState(false);
  const [infoGenerate, setInfoGenerate] = useState(null);
  const [zoom, setZoom] = useState(1);
  const [nilaiInput, setNilaiInput] = useState({});
  const [menyimpanDrawer, setMenyimpanDrawer] = useState(null);
  const [drawer, setDrawer] = useState(null);
  const [hoverId, setHoverId] = useState(null);
  const scrollRef = useRef(null);
  const [shadowKiri, setShadowKiri] = useState(false);
  const [shadowKanan, setShadowKanan] = useState(false);
  const [modePratinjau16, setModePratinjau16] = useState(() => {
    if (typeof window === "undefined") return false;
    return new URLSearchParams(window.location.search).has("preview16");
  });

  // Muat daftar cabang lomba sekali saja
  useEffect(() => {
    let cancelled = false;
    (async () => {
      setMemuat(true); setError(null);
      try {
        const cData = await api("/cabang-lomba");
        const listCabang = extractList(cData);
        if (cancelled) return;
        setCabang(listCabang);
        if (listCabang.length > 0) {
          setFilterCabang(prev => prev || listCabang[0]._id);
        }
      } catch (e) {
        if (!cancelled) setError(e.message);
      } finally {
        if (!cancelled) setMemuat(false);
      }
    })();
    return () => { cancelled = true; };
  }, [api]);

  // Muat data peserta ketika filterCabang berubah
  useEffect(() => {
    if (!filterCabang) return;
    let cancelled = false;
    (async () => {
      setMemuat(true); setError(null);
      try {
        const pertandinganEndpoint = isAdmin ? `/admin/pertandingan?cabang_lomba_id=${filterCabang}` : `/juri/pertandingan?cabang_lomba_id=${filterCabang}&view=bagan`;
        const [pData, aData, tData] = await Promise.all([
          api(`/juri/penilaian?cabang_lomba_id=${filterCabang}`),
          api(`/juri/aspek-penilaian?cabang_lomba_id=${filterCabang}`),
          api(pertandinganEndpoint).catch(() => ({ data: [] }))
        ]);
        if (cancelled) return;
        setPeserta(extractList(pData));
        const rawAspek = extractList(aData);
        const namaCabangDiSini = cabang.find(c => c._id === filterCabang)?.nama_cabang || "";
        if (getCompetitionSchema(namaCabangDiSini).mode === "seri" && rawAspek.length === 0) {
          rawAspek.push(
            { _id: "renang-catatan-waktu-fallback", nama_aspek: "Catatan Waktu", indikator: "Waktu tercepat pada nomor yang dilombakan", bobot_persen: 90, tipe_input: "waktu", urutan: 1 },
            { _id: "renang-validitas-fallback", nama_aspek: "Validitas Perlombaan", indikator: "Valid / DQ", bobot_persen: 10, tipe_input: "status_dropdown", opsi_dropdown: ["Valid", "DQ"], urutan: 2 }
          );
        }
        setAspek(rawAspek);
        setPertandingan(extractList(tData));
      } catch (e) {
        if (!cancelled) setError(e.message);
      } finally {
        if (!cancelled) setMemuat(false);
      }
    })();
    return () => { cancelled = true; };
  }, [api, filterCabang]);

  const namaCabangAktif = cabang.find(c => c._id === filterCabang)?.nama_cabang || "";
  const skemaLomba = getCompetitionSchema(namaCabangAktif);
  const isBaganCabang = skemaLomba.mode === "bagan";
  const isRenang = skemaLomba.mode === "seri";
  const isLangsung = skemaLomba.mode === "individual";

  const isAdmin = role === "admin_provinsi" || role === "verifikator" || role === "admin_verifikator";

  // Aspek efektif: jika mode seri (Renang) & aspek kosong → fallback agar field input SELALU tampil
  const ASPEK_RENANG_FALLBACK = [
    { _id: "renang-fallback-waktu", nama_aspek: "Catatan Waktu", indikator: "Waktu tercepat pada nomor yang dilombakan", bobot_persen: 90, tipe_input: "waktu", urutan: 1 },
    { _id: "renang-fallback-validitas", nama_aspek: "Validitas Perlombaan", indikator: "Valid / DQ", bobot_persen: 10, tipe_input: "status_dropdown", opsi_dropdown: ["Valid", "DQ"], urutan: 2 },
  ];
  const aspekEfektif = isRenang && aspek.length === 0 ? ASPEK_RENANG_FALLBACK : aspek;

  // ── Bagan dari backend (dokumen pertandingan resmi) ───────────────────────
  const bagan = useMemo(() => {
    try {
      if (isRenang) {
        return generateRenangRounds(peserta, aspek.some(a => a.tipe_input === "waktu"));
      }
      if (isBaganCabang && !skemaLomba.ignoreBackendBracket && pertandingan.length > 0) {
        const norm = (mm) => {
          const hp = mm.hasil_penilaian || {};
          const skor = (key, fallback) => {
            const v = hp[key];
            if (typeof v === "number") return v;
            const s = typeof hp[fallback] === "number" ? hp[fallback] : (typeof hp[fallback] === "string" ? parseFloat(hp[fallback]) || 0 : 0);
            return s;
          };
          return {
            ...mm,
            _id: mm._id || mm.id,
            p1: mm.peserta1 || null,
            p2: mm.peserta2 || null,
            winner: mm.pemenang || null,
            status: mm.status || "menunggu",
            isBye: mm.status === "bye",
            s1: skor("nilai_kunci_1", "total_1"),
            s2: skor("nilai_kunci_2", "total_2"),
          };
        };
        const grouped = {};
        pertandingan.forEach(mm => {
          const b = mm.babak || "Penyisihan";
          (grouped[b] = grouped[b] || []).push(norm(mm));
        });
        const maxB = arr => arr.reduce((mx, x) => Math.max(mx, Number(x.nomor_bagan) || 0), 0);
        const order = Object.keys(grouped).sort((a, b) => maxB(grouped[b]) - maxB(grouped[a]));
        return order.map(b => ({ namaBabak: b, matches: grouped[b], fromDB: true }));
      }
      if (isBaganCabang) {
        // Fallback: belum ada bagan resmi → skeleton lama.
        const pertandinganUntukSkeleton = skemaLomba.ignoreBackendBracket
          ? ambilPertandinganBabakAwal(pertandingan)
          : pertandingan;
        return generateBracketSkeleton(peserta, aspek.some(a => a.tipe_input === "waktu"), [], "auto", pertandinganUntukSkeleton);
      }
      return [];
    } catch (e) {
      console.error("Error generating bracket:", e);
      return [];
    }
  }, [peserta, aspek, filterCabang, cabang, pertandingan, isBaganCabang, isRenang]);

  const adaSelesai = pertandingan.some(m => m.status === "selesai");

  // Peserta yang maju karena BYE di babak sebelumnya → badge "BYE".
  const handleSwapBye = async (matchId, newPesertaId) => {
    if (!newPesertaId) return;
    if (!window.confirm("Yakin ingin menukar peserta BYE ini?")) return;
    try {
      await api("/admin/pertandingan/swap-bye", {
        method: "PUT",
        body: JSON.stringify({ match_id: matchId, peserta_id: newPesertaId }),
        headers: { "Content-Type": "application/json" }
      });
      const tData = await api(`/admin/pertandingan?cabang_lomba_id=${filterCabang}`);
      setPertandingan(extractList(tData));
    } catch (e) {
      alert("Gagal menukar BYE: " + e.message);
    }
  };

  const handleGenerate = async () => {
    if (adaSelesai) {
      alert("Bagan tidak bisa di-generate ulang: sudah ada pertandingan yang selesai di cabang ini.");
      return;
    }
    const ok = window.confirm(
      "Generate ulang bagan akan MENGHAPUS semua pertandingan lama cabang ini " +
      "dan menyusun ulang sesuai peserta VALID terbaru (seeding " + (seedMode === "acak" ? "acak" : "urutan abjad") + "). Lanjutkan?"
    );
    if (!ok) return;
    setMengenerate(true); setInfoGenerate(null);
    try {
      const res = await api("/admin/bagan/generate", {
        method: "POST",
        body: JSON.stringify({ cabang_lomba_id: filterCabang, seed: seedMode }),
        headers: { "Content-Type": "application/json" }
      });
      if (res.mode === "langsung_juara") {
        setInfoGenerate(res.pesan || "Hanya 1 peserta VALID — otomatis Juara 1.");
      } else {
        const d = res.data || {};
        setInfoGenerate(`Bagan dibuat: ${d.jumlah_peserta} peserta → ${d.jumlah_slot} slot, ${d.jumlah_bye} BYE (${(d.babak || []).join(" → ")}).`);
      }
      const tData = await api(`/admin/pertandingan?cabang_lomba_id=${filterCabang}`);
      setPertandingan(extractList(tData));
    } catch (e) {
      alert("Gagal: " + e.message);
    } finally {
      setMengenerate(false);
    }
  };

  const waktuMode = aspek.some(a => a.tipe_input === "waktu");
  const fmtSkor = (v) => {
    if (typeof v !== "number") return v;
    if (!waktuMode) return v;
    if (v < 60) return v.toFixed(2);
    const m = Math.floor(v / 60);
    const s = (v % 60).toFixed(2).padStart(5, "0");
    return `${m}:${s}`;
  };

  // Waktu/nilai peserta pada suatu babak (Renang — sistem seri). Peserta
  // berstatus khusus (DNS/DNF/DQ) dianggap tidak sah → tidak dihitung &
  // tidak lanjut ke babak berikutnya (aturan lomba renang).
  const waktuBabak = (p, namaBabak) => {
    const r = (p.riwayat_penilaian || []).find(x => x && x.babak === namaBabak);
    if (!r || r.status_khusus) return null;
    return (r.total_nilai !== undefined && r.total_nilai !== null) ? r.total_nilai : null;
  };

  const badgeBye = (p) => {
    if (!p) return null;
    const id = p._id || p.id;
    return (
      <span style={{ display: "inline-block", marginLeft: 8, padding: "1px 8px", borderRadius: 10, background: "#f59f0b", color: "#fff", fontSize: 10, fontWeight: 800, verticalAlign: "middle" }}>
        BYE
      </span>
    );
  };

  // Info kolom babak: jumlah peserta (distinct), pertandingan, dan BYE —
  // ditampilkan sebagai indikator header tiap kolom.
  const infoKolomBabak = (b) => {
    const matches = b.matches || [];
    const pesertaSet = new Set();
    let byeCount = 0;
    matches.forEach((m) => {
      if (m.p1) pesertaSet.add(m.p1._id || m.p1.id);
      if (m.p2) pesertaSet.add(m.p2._id || m.p2.id);
      if (m.status === "bye" || m.isBye) byeCount++;
    });
    return { peserta: pesertaSet.size, pertandingan: matches.length, bye: byeCount };
  };

  // ── Mode pratinjau 16 peserta (data contoh, TIDAK menyentuh server) ──────
  const NAMA_DEMO_16 = [
    "Ahmad Fauzi", "Budi Santoso", "Citra Dewi", "Dedi Kurniawan",
    "Eka Pratiwi", "Fajar Ramadhan", "Gita Lestari", "Hendra Wijaya",
    "Indah Permata", "Joko Susilo", "Kartika Sari", "Lukman Hakim",
    "Maya Anggraini", "Nanda Pratama", "Oktavia Puspita", "Rendra Mahesa",
  ];
  const demoBagan16 = useMemo(() => {
    if (!modePratinjau16) return [];
    const babakNamaDemo = [8, 4, 2, 1].map(c => (
      c === 8 ? "16 Besar" : c === 4 ? "Perempat Final" : c === 2 ? "Semifinal" : "Final"
    ));
    const demoPeserta = NAMA_DEMO_16.map((nama, i) => ({
      _id: "demo-" + (i + 1),
      nama_lengkap: nama,
      sekolah: { nama_sekolah: "SMA Negeri " + (i + 1) + " Surabaya" },
      riwayat_penilaian: babakNamaDemo.map(b => ({ babak: b, total_nilai: 1000 - i })),
    }));
    return generateBracketSkeleton(demoPeserta, false, [], "auto", []);
  }, [modePratinjau16]);
  const tampilBagan = modePratinjau16 ? demoBagan16 : bagan;

  // ── Bagan gaya FIFA World Cup (tampilan saja; logika tidak diubah) ────────
  const getIdP = (p) => getPesertaId(p) || null;
  const inisial = (nama) => {
    const w = String(nama || "?").split(/\s+/).filter(Boolean);
    const a = (w[0] || "?")[0] || "?";
    const b = (w[1] || "")[0] || "";
    return (a + b).toUpperCase();
  };
  const jalurDari = (rounds, idAwal) => {
    const set = new Set();
    if (!idAwal || !rounds) return set;
    let cur = idAwal;
    for (let r = 0; r < rounds.length; r++) {
      const j = (rounds[r].matches || []).findIndex(m => getIdP(m.p1) === cur || getIdP(m.p2) === cur);
      if (j < 0) break;
      set.add(r + "-" + j);
      const w = getIdP(rounds[r].matches[j]?.winner);
      if (!w || w === cur) break;
      cur = w;
    }
    return set;
  };
  const updateScrollShadow = () => {
    const el = scrollRef.current;
    if (!el) return;
    setShadowKiri(el.scrollLeft > 6);
    setShadowKanan(Math.ceil(el.scrollLeft + el.clientWidth) < el.scrollWidth - 6);
  };
  useEffect(() => { updateScrollShadow(); }, [tampilBagan, zoom]);

  // Renang: penetapan juara 1/2/3 OTOMATIS tersimpan ke data resmi begitu
  // Final dinilai lengkap (≥2 finalis valid) — perilaku sama seperti Panjat
  // Tebing yang otomatis menetapkan juara dari hasil Final. Hanya menyimpan
  // bila peringkat hasil beda dari yang tersimpan (pengecekan tiap muat ulang).
  const autoJuaraRef = useRef("");
  useEffect(() => {
    if (!isRenang || !isAdmin || modePratinjau16) return;
    const rounds = Array.isArray(tampilBagan) ? tampilBagan : [];
    if (rounds.length < 2) return;
    const fb = rounds[rounds.length - 1];
    const fHeat = (fb.heats || [])[0] || [];
    const dengan = fHeat.map(p => ({ p, t: waktuBabak(p, fb.namaBabak) })).filter(x => x.t !== null);
    if (dengan.length < 2) return;
    dengan.sort((a, c) => a.t - c.t);
    const j1 = dengan[0].p, j2 = dengan[1].p;
    const prevR = rounds[rounds.length - 2];
    const finalIds = new Set(fHeat.map(p => getIdP(p)));
    const kandidat = (prevR.heats || []).flat()
      .map(p => (finalIds.has(getIdP(p)) ? null : { p, t: waktuBabak(p, prevR.namaBabak) }))
      .filter(x => x && x.t !== null)
      .sort((a, c) => a.t - c.t);
    if (kandidat.length === 0) return;
    const j3 = kandidat[0].p;
    const ids = [getIdP(j1), getIdP(j2), getIdP(j3)];
    const sig = JSON.stringify(ids);
    if (autoJuaraRef.current === sig) return;
    (async () => {
      try {
        const rankData = await api(`/admin/perhitungan/${filterCabang}`).catch(() => null);
        const stored = (rankData && rankData.juara) || {};
        if ([stored.juara_1, stored.juara_2, stored.juara_3].every((x, i) => x === ids[i])) return;
        await api(`/admin/penilaian/${ids[0]}/juara`, {
          method: "POST",
          body: JSON.stringify({ cabang_lomba_id: filterCabang, juara_1: ids[0], juara_2: ids[1], juara_3: ids[2] }),
          headers: { "Content-Type": "application/json" }
        });
        autoJuaraRef.current = sig;
      } catch (e) {
        console.error("Auto penetapan juara Renang gagal:", e.message);
      }
    })();
  }, [tampilBagan, filterCabang, role]);

  const fifaDims = useMemo(() => {
    const rounds = tampilBagan;
    if (!Array.isArray(rounds) || rounds.length < 2) return { W: 0, H: 0 };
    const k = rounds.length - 2;
    const M = (rounds[0].matches || []).length;
    const ROW = M <= 8 ? 66 : M <= 16 ? 60 : M <= 32 ? 46 : 36;
    const CW = 152;
    const COL = CW + 64;
    const CENTER = 244;
    return { W: 2 * COL * (k + 1) + CENTER, H: M * ROW + 96 };
  }, [tampilBagan]);

  // Ukuran papan untuk Renang (seri): kolom per babak + kartu JUARA di ujung.
  const seriDims = useMemo(() => {
    const rounds = Array.isArray(tampilBagan) ? tampilBagan : [];
    const CW = 250, GAPX = 72, PAD_TOP = 54, ROWH = 20, CARD_PAD = 46, CHAMP_W = 220;
    const colH = (b) => {
      const heats = b.heats || [];
      const slotH = Math.max(1, ...heats.map(h => Math.max(h.length, 2))) * ROWH + CARD_PAD;
      return Math.max(1, heats.length) * slotH;
    };
    const maxH = Math.max(PAD_TOP + 200, ...rounds.map(colH), 240);
    const W = rounds.length * (CW + GAPX) + CHAMP_W + 24;
    return { W, H: maxH + 40 };
  }, [tampilBagan]);

  // Bagan Renang gaya Panjat Tebing: kolom per babak, satu kartu = satu SERI
  // (pertandingan) berisi 1-8 peserta. Waktu terbaik per seri di-highlight
  // emas + LANJUT; klik kartu → drawer penilaian juri.
  const renderSeriFifa = (rounds) => {
    if (!Array.isArray(rounds) || rounds.length === 0) return null;
    const CW = 250, GAPX = 72, PAD_TOP = 54, ROWH = 20, CARD_PAD = 46, CHAMP_W = 220;
    const idOf = (p) => (p && (p._id || p.id)) || "";
    const perHeatH = (h) => Math.max(h.length, 2) * ROWH + CARD_PAD;
    const slotH = (b) => Math.max(1, ...(b.heats || []).map(h => Math.max(h.length, 2))) * ROWH + CARD_PAD;
    const colH = (b) => Math.max(1, (b.heats || []).length) * slotH(b);
    const heatTerbaik = (b, heat) => {
      const dengan = heat.map(p => ({ p, t: waktuBabak(p, b.namaBabak) })).filter(x => x.t !== null);
      return dengan.length > 0 ? dengan.reduce((a, c) => (c.t < a.t ? c : a)) : null;
    };
    const cols = [];
    const segs = [];

    rounds.forEach((b, r) => {
      const heats = b.heats || [];
      const sh = slotH(b);
      const x0 = r * (CW + GAPX) + 12;
      const totalPeserta = heats.reduce((a, h) => a + h.length, 0);
      const kapasitas = heats.length * 8;
      const byeCol = Math.max(0, kapasitas - totalPeserta);
      cols.push(
        <div key={"chip" + r} style={{ position: "absolute", left: x0, top: 8, width: CW, textAlign: "center", zIndex: 3 }}>
          <span style={{ display: "inline-block", padding: "3px 10px", borderRadius: 999, background: "rgba(201,150,44,0.12)", border: "1px solid rgba(201,150,44,0.35)", color: "#C9962C", fontSize: 10.5, fontWeight: 800, letterSpacing: 0.4, whiteSpace: "nowrap" }}>
            {b.namaBabak} · {heats.length} seri · {totalPeserta} peserta{byeCol > 0 ? ` · ${byeCol} BYE` : ""}
          </span>
        </div>
      );
      heats.forEach((heat, hi) => {
        const terbaik = heatTerbaik(b, heat);
        const yT = PAD_TOP + hi * sh;
        const ch = perHeatH(heat);
        cols.push(
          <div
            key={"k" + r + hi}
            onClick={() => bukaDrawerSeri(heat, b.namaBabak, hi + 1)}
            title="Klik untuk menilai seri (pertandingan)"
            style={{ position: "absolute", left: x0, top: yT, width: CW, height: ch, background: "linear-gradient(180deg, #152A45 0%, #0E1F36 100%)", border: terbaik ? "1.5px solid #C9962C" : "1px solid rgba(163,183,213,0.30)", borderRadius: 8, overflow: "hidden", cursor: "pointer", boxShadow: terbaik ? "0 0 0 2px rgba(201,150,44,0.16), 0 8px 18px rgba(0,0,0,0.5)" : "0 3px 8px rgba(0,0,0,0.35)", zIndex: 2 }}
          >
            <div style={{ padding: "5px 10px", display: "flex", justifyContent: "space-between", alignItems: "center", background: "rgba(201,150,44,0.12)", borderBottom: "1px solid rgba(163,183,213,0.22)", color: "#C9962C", fontSize: 10.5, fontWeight: 800, letterSpacing: 0.3 }}>
              <span>Seri {hi + 1}</span>
              <span style={{ display: "flex", alignItems: "center", gap: 8 }}>
                <span>{heat.length} peserta</span>
                <button
                  onClick={(e) => { e.stopPropagation(); bukaDrawerSeri(heat, b.namaBabak, hi + 1); }}
                  style={{ padding: "2px 10px", borderRadius: 999, background: "#C9962C", color: "#0B1F36", border: "none", fontSize: 9, fontWeight: 900, letterSpacing: 0.5, cursor: "pointer" }}
                >
                  NILAI
                </button>
              </span>
            </div>
            {heat.map((p, pi) => {
              const t = waktuBabak(p, b.namaBabak);
              const menang = terbaik !== null && idOf(terbaik.p) === idOf(p);
              return (
                <div key={pi} style={{ display: "flex", alignItems: "center", gap: 7, padding: "4px 10px", minHeight: ROWH, borderTop: "1px solid rgba(163,183,213,0.14)", background: menang ? "rgba(201,150,44,0.15)" : "transparent" }}>
                  <span style={{ flex: "0 0 auto", width: 16, height: 16, borderRadius: 8, background: menang ? "#C9962C" : "rgba(255,255,255,0.16)", color: menang ? "#0B1F36" : "#FFFFFF", fontSize: 8, fontWeight: 800, display: "flex", alignItems: "center", justifyContent: "center" }}>
                    {inisial(p.nama_lengkap)}
                  </span>
                  <span style={{ flex: 1, fontSize: 10.5, fontWeight: menang ? 800 : 500, color: "#FFFFFF", whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis", minWidth: 0 }}>
                    {p.nama_lengkap}
                    {menang && <span style={{ marginLeft: 6, padding: "0 6px", borderRadius: 8, background: "#C9962C", color: "#0B1F36", fontSize: 8, fontWeight: 900, flex: "0 0 auto" }}>LANJUT</span>}
                  </span>
                  <span style={{ color: menang ? "#FFD98A" : "rgba(255,255,255,0.75)", fontSize: 10.5, fontWeight: 800, minWidth: 34, textAlign: "right" }}>
                    {t !== null ? fmtSkor(t) : "—"}
                  </span>
                </div>
              );
            })}
          </div>
        );
        // Garis penghubung antar babak (konvergen menuju final), emas bila seri sudah dinilai
        if (r < rounds.length - 1) {
          const next = rounds[r + 1];
          const nh = Math.max(1, (next.heats || []).length);
          const j = Math.min(nh - 1, Math.floor((hi * nh) / Math.max(1, heats.length)));
          const nxtHeat = (next.heats || [])[j] || heat;
          const yA = yT + ch / 2;
          const yB = PAD_TOP + j * slotH(next) + perHeatH(nxtHeat) / 2;
          const gold = terbaik !== null;
          const thick = gold ? 2.5 : 1.5;
          const col = gold ? "#C9962C" : "rgba(148,165,190,0.65)";
          const xA = x0 + CW, xB = (r + 1) * (CW + GAPX) + 12, mx = (xA + xB) / 2;
          segs.push(
            <div key={"h1" + r + hi} style={{ position: "absolute", left: xA, top: yA - thick / 2, width: mx - xA, height: thick, background: col, opacity: gold ? 1 : 0.7 }} />,
            <div key={"v" + r + hi} style={{ position: "absolute", left: mx - thick / 2, top: Math.min(yA, yB), height: Math.abs(yB - yA), width: thick, background: col, opacity: gold ? 1 : 0.7 }} />,
            <div key={"h2" + r + hi} style={{ position: "absolute", left: mx, top: yB - thick / 2, width: xB - mx, height: thick, background: col, opacity: gold ? 1 : 0.7 }} />
          );
        }
      });
    });

    // Kartu JUARA di ujung bagan
    const fb = rounds[rounds.length - 1];
    const fHeat = (fb.heats || [])[0];
    const finalDengan = (fHeat || [])
      .map(p => ({ p, t: waktuBabak(p, fb.namaBabak) }))
      .filter(x => x.t !== null)
      .sort((a, c) => a.t - c.t);
    const juara1 = finalDengan[0] || null;
    const juara2 = finalDengan[1] || null;
    // JUARA 3 otomatis: waktu terbaik di babak sebelum Final (Semifinal/
    // Penyisihan) di antara peserta yang TIDAK lolos ke Final. Kalau babak
    // sebelumnya belum dinilai, fallback ke urutan ketiga Final.
    let juara3 = null;
    const prevR = rounds[rounds.length - 2];
    if (prevR) {
      const finalIds = new Set((fHeat || []).map(p => idOf(p)));
      const kandidat = (prevR.heats || [])
        .flat()
        .map(p => (finalIds.has(idOf(p)) ? null : { p, t: waktuBabak(p, prevR.namaBabak) }))
        .filter(x => x && x.t !== null)
        .sort((a, c) => a.t - c.t);
      if (kandidat.length > 0) juara3 = kandidat[0];
    }
    if (!juara3 && finalDengan.length >= 3) juara3 = finalDengan[2];
    const chX = rounds.length * (CW + GAPX) + 12;
    const chY = PAD_TOP + 8;
    if (fHeat && finalDengan.length > 0) {
      const yA = PAD_TOP + perHeatH(fHeat) / 2;
      const yB = chY + 26;
      const xA = chX - GAPX * 0.35, xB = chX, mx = (xA + xB) / 2;
      segs.push(
        <div key="f1" style={{ position: "absolute", left: xA, top: yA - 1.25, width: mx - xA, height: 2.5, background: "#C9962C" }} />,
        <div key="f2" style={{ position: "absolute", left: mx - 1.25, top: Math.min(yA, yB), height: Math.abs(yB - yA), width: 2.5, background: "#C9962C" }} />,
        <div key="f3" style={{ position: "absolute", left: mx, top: yB - 1.25, width: xB - mx, height: 2.5, background: "#C9962C" }} />
      );
    }
    const barisJuara = (label, txtColor, j) => (
      <div key={label} style={{ display: "flex", alignItems: "center", gap: 7, padding: "4px 10px", minHeight: 22, borderTop: "1px solid rgba(163,183,213,0.14)", background: j ? "rgba(201,150,44,0.15)" : "transparent" }}>
        <span style={{ flex: "0 0 auto", fontSize: 10, fontWeight: 800, color: txtColor, minWidth: 76 }}>{label}</span>
        <span style={{ flex: 1, fontSize: 11, fontWeight: j ? 800 : 500, color: "#FFFFFF", whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis", minWidth: 0 }}>
          {j ? j.p.nama_lengkap : "—"}
        </span>
        <span style={{ color: txtColor, fontSize: 10.5, fontWeight: 800, minWidth: 34, textAlign: "right" }}>
          {j && j.t !== null ? fmtSkor(j.t) : ""}
        </span>
      </div>
    );
    cols.push(
      <div key="champ" style={{ position: "absolute", left: chX, top: chY, width: CHAMP_W, background: "linear-gradient(180deg, #1B2B4A 0%, #0E1F36 100%)", border: "2px solid #C9962C", borderRadius: 10, overflow: "hidden", boxShadow: "0 0 0 3px rgba(201,150,44,0.18), 0 10px 24px rgba(0,0,0,0.55)", zIndex: 2 }}>
        <div style={{ padding: "8px 10px", display: "flex", alignItems: "center", justifyContent: "center", gap: 8, background: "rgba(201,150,44,0.16)", color: "#FFD98A", fontSize: 12, fontWeight: 900, letterSpacing: 1 }}>
          <Trophy size={16} color="#FFD98A" /> JUARA
        </div>
        {barisJuara("JUARA 1", "#FFD98A", juara1)}
        {barisJuara("JUARA 2", "#CDD7E4", juara2)}
        {barisJuara("JUARA 3", "#D9A066", juara3)}
      </div>
    );

    return (
      <div style={{ position: "relative", width: seriDims.W, height: seriDims.H }}>
        {segs}
        {cols}
      </div>
    );
  };

  const renderBaganFifa = (sumber) => {
    if (!Array.isArray(sumber) || sumber.length < 2) return null;
    const rounds = sumber;
    const k = rounds.length - 2;
    const M = (rounds[0].matches || []).length;
    if (M < 2) return null;
    const ROW = M <= 8 ? 66 : M <= 16 ? 60 : M <= 32 ? 46 : 36;
    const CH = Math.max(30, ROW - 13);
    const CW = 152;
    const COL = CW + 64;
    const CENTER = 244;
    const ks = COL * (k + 1);
    const LINK = ks + CENTER;
    const PAD_TOP = 44;
    const yOf = (r, j) => (r === 0 ? (j + 0.5) : (j * Math.pow(2, r) + Math.pow(2, r - 1))) * ROW + PAD_TOP;
    const finY = yOf(k + 1, 0);
    const finalW = 216;
    const finalX = ks + (CENTER - finalW) / 2;
    const champPath = jalurDari(rounds, getIdP(rounds[rounds.length - 1]?.matches?.[0]?.winner));
    const hoverPath = jalurDari(rounds, hoverId);
    const onChain = (r, j) => champPath.has(r + "-" + j) || hoverPath.has(r + "-" + j);
    const HEAD = [];
    const CARDS = [];
    const SEGS = [];

    // Chip nama babak per kolom (kiri: babak awal → Semifinal; kanan: mirror)
    for (let r = 0; r <= k; r++) {
      const babak = rounds[r];
      const info = infoKolomBabak(babak);
      const chip = (x, align) => (
        <div key={"chip" + r + align} style={{
          position: "absolute", top: 6, left: x, width: COL, textAlign: align,
          pointerEvents: "none",
        }}>
          <span style={{
            display: "inline-block", padding: "3px 10px", borderRadius: 999,
            background: "rgba(201,150,44,0.12)", border: "1px solid rgba(201,150,44,0.35)",
            color: "#C9962C", fontSize: 10.5, fontWeight: 800, letterSpacing: 0.4, whiteSpace: "nowrap",
          }}>
            {babak.namaBabak} · {info.pertandingan} partai{info.bye > 0 ? ` · ${info.bye} BYE` : ""}
          </span>
        </div>
      );
      HEAD.push(chip(r * COL, "left"));
      HEAD.push(chip(LINK + (k - r) * COL, "right"));
    }

    const kartuFifa = (m, babakNama, noUrut, x, yT, chain) => (
      <div
        key={"k" + x + yT}
        onClick={() => { if (m && (m.p1 || m.p2)) bukaDrawer(m, babakNama, noUrut); }}
        onMouseEnter={() => setHoverId(getIdP(m?.p1) || getIdP(m?.p2))}
        onMouseLeave={() => setHoverId(null)}
        style={{
          position: "absolute", left: x, top: yT, width: CW, height: CH, cursor: "pointer",
          borderRadius: 8, overflow: "hidden", background: "linear-gradient(180deg, #152A45 0%, #0E1F36 100%)",
          border: chain ? "1.5px solid #C9962C" : "1px solid rgba(163,183,213,0.30)",
          boxShadow: chain ? "0 0 0 2px rgba(201,150,44,0.16), 0 8px 18px rgba(0,0,0,0.5)" : "0 3px 8px rgba(0,0,0,0.35)",
          zIndex: 2, display: "flex", flexDirection: "column",
        }}
      >
        {[m.p1, m.p2].map((p, si) => {
          const rowMenang = p && getIdP(m.winner) === getIdP(p);
          const skor = si === 0 ? m.s1 : m.s2;
          const isByeRow = m.isBye && rowMenang;
          return (
            <div key={si} style={{
              flex: 1, display: "flex", alignItems: "center", gap: 7, padding: "0 8px",
              minHeight: 0, borderTop: si === 1 ? "1px solid rgba(163,183,213,0.22)" : "none",
              background: rowMenang ? "rgba(201,150,44,0.15)" : "transparent",
            }}>
              <span style={{
                flex: "0 0 auto", width: 18, height: 18, borderRadius: 9,
                background: rowMenang ? "#C9962C" : "rgba(255,255,255,0.16)",
                color: rowMenang ? "#0B1F36" : "#FFFFFF", fontSize: 8.5, fontWeight: 800,
                display: "flex", alignItems: "center", justifyContent: "center",
              }}>
                {p ? inisial(p.nama_lengkap) : "?"}
              </span>
              <span style={{
                flex: 1, fontSize: 11, fontWeight: rowMenang ? 800 : 500, color: "#FFFFFF",
                whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis",
                display: "flex", alignItems: "center", minWidth: 0,
              }}>
                {p ? p.nama_lengkap : <i style={{ color: "rgba(255,255,255,0.45)", fontStyle: "normal" }}>Menunggu</i>}
                {isByeRow && <span style={{
                  marginLeft: 5, padding: "0 5px", borderRadius: 8,
                  background: "#C9962C", color: "#0B1F36", fontSize: 8, fontWeight: 900, flex: "0 0 auto",
                }}>BYE</span>}
              </span>
              <span style={{
                color: rowMenang ? "#FFD98A" : "rgba(255,255,255,0.75)",
                fontSize: 11.5, fontWeight: 800, minWidth: 34, textAlign: "right",
              }}>
                {typeof skor === "number" ? fmtSkor(skor) : "-"}
              </span>
            </div>
          );
        })}
      </div>
    );

    // Kartu kiri (slot 1..M/2) dan kanan (M/2+1..M)
    for (let r = 0; r <= k; r++) {
      const babak = rounds[r];
      const countB = (babak.matches || []).length;
      const local = Math.floor(countB / 2);
      for (let side = 0; side < 2; side++) {
        const isKiri = side === 0;
        const colX = isKiri ? r * COL : LINK + (k - r) * COL;
        for (let jj = 0; jj < local; jj++) {
          const jG = isKiri ? jj : local + jj;
          const m = babak.matches[jG];
          if (!m) continue;
          const chain = onChain(r, jG);
          CARDS.push(kartuFifa(m, babak.namaBabak, jG + 1, colX, yOf(r, jG) - CH / 2, chain));
          const xv = isKiri ? colX + CW + 8 : colX - 8;
          const yS = yOf(r, jG);
          if (r < k) {
            if (jG % 2 === 1) {
              const yA = yOf(r, jG - 1);
              const yB = yOf(r, jG);
              const tJ = Math.floor(jG / 2);
              const yT = yOf(r + 1, tJ);
              const xTE = (r + 1) === k + 1
                ? (isKiri ? finalX : finalX + finalW)
                : (isKiri ? (r + 1) * COL : (LINK + (k - (r + 1)) * COL) + CW);
              const gold = onChain(r, jG - 1) || onChain(r, jG) || onChain(r + 1, tJ);
              const thick = gold ? 2.5 : 1.5;
              const op = gold ? 1 : 0.7;
              const col = gold ? "#C9962C" : "rgba(148,165,190,0.65)";
              SEGS.push(
                <div key={"h1" + r + side + jG} style={{ position: "absolute", left: xv, top: yA - thick / 2, width: 8, height: thick, background: col, opacity: op }} />,
                <div key={"h2" + r + side + jG} style={{ position: "absolute", left: xv, top: yB - thick / 2, width: 8, height: thick, background: col, opacity: op }} />,
                <div key={"v" + r + side + jG} style={{ position: "absolute", left: xv - thick / 2, top: Math.min(yA, yB), height: Math.abs(yB - yA), width: thick, background: col, opacity: op }} />,
                <div key={"h3" + r + side + jG} style={{ position: "absolute", left: Math.min(xv, xTE), top: yT - thick / 2, width: Math.abs(xTE - xv), height: thick, background: col, opacity: op }} />
              );
            }
          } else if (r === k) {
            const xTE = isKiri ? finalX : finalX + finalW;
            const gold = onChain(r, jG) || onChain(k + 1, 0);
            const thick = gold ? 2.5 : 1.5;
            const op = gold ? 1 : 0.75;
            const col = gold ? "#C9962C" : "rgba(148,165,190,0.65)";
            const bendX = isKiri ? xv + (xTE - xv) * 0.5 : xv - (xv - xTE) * 0.5;
            SEGS.push(
              <div key={"sfh1" + side} style={{ position: "absolute", left: xv, top: yS - thick / 2, width: 8, height: thick, background: col, opacity: op }} />,
              <div key={"sfh2" + side} style={{ position: "absolute", left: Math.min(xv, bendX), top: yS - thick / 2, width: Math.abs(bendX - xv), height: thick, background: col, opacity: op }} />,
              <div key={"sfv" + side} style={{ position: "absolute", left: bendX - thick / 2, top: Math.min(yS, finY), height: Math.abs(finY - yS), width: thick, background: col, opacity: op }} />,
              <div key={"sfh3" + side} style={{ position: "absolute", left: Math.min(bendX, xTE), top: finY - thick / 2, width: Math.abs(xTE - bendX), height: thick, background: col, opacity: op }} />
            );
          }
        }
      }
    }

    // ── Kartu JUARA (tengah) ───────────────────────────────────────────────
    const finalMatch = rounds[k + 1]?.matches?.[0] || null;
    const juara = finalMatch?.winner || null;
    const juaraId = getIdP(juara);
    const runnerUp = finalMatch && juaraId
      ? (finalMatch.p1 && juaraId === getIdP(finalMatch.p1) ? finalMatch.p2 : finalMatch.p1)
      : null;
    const sfMatches = rounds[k]?.matches || [];
    const losers3 = sfMatches.map(m => {
      const w = getIdP(m.winner);
      if (!w) return null;
      return getIdP(m.p1) === w ? m.p2 : m.p1;
    }).filter(Boolean);
    const showThird = losers3.length === 2 && rounds.length >= 3;
    const CHAMP_H = 122;

    // ── Perebutan Juara 3: nilai tersimpan babak "Perebutan Juara 3" ──────
    const riwayatBabakPeserta = (p, bab) => {
      if (!p) return null;
      const id = p._id || p.id;
      const src = peserta.find(q => (q._id || q.id) === id);
      const rw = (src && src.riwayat_penilaian) || p.riwayat_penilaian || [];
      return rw.find(x => x.babak === bab) || null;
    };
    const isBuluTangkis3 = aspek.some(a => a.nama_aspek === "Game 1 Peserta");
    const nilaiAspek3 = (r, nama) => Number((r?.nilai_per_aspek || []).find(na => na.nama_aspek === nama)?.nilai_raw || 0);
    // Nilai kunci riwayat: Panjat Tebing — kategori speed (waktu terkecil menang)
    // didahulukan, lalu lead (hold terbanyak menang); selain itu total_nilai.
    const riwayatNilaiKunci = (r) => {
      const kecilDasar = aspek.some(a => a.tipe_input === "waktu");
      if (!r) return { nilai: 0, kecil: kecilDasar };
      for (const k of ["speed", "lead"]) {
        const namaK = (aspek.find(a => a.kategori === k) || {}).nama_aspek;
        if (!namaK) continue;
        const na = (r.nilai_per_aspek || []).find(x => x.nama_aspek === namaK);
        if (na && typeof na.nilai_num === "number" && na.nilai_num > 0) {
          return { nilai: na.nilai_num, kecil: k === "speed" };
        }
      }
      return { nilai: Number(r.total_nilai || 0), kecil: kecilDasar };
    };
    const skor3Awal = { s1: 0, s2: 0, winner: null, ada: false };
    const r3A = riwayatBabakPeserta(losers3[0], "Perebutan Juara 3");
    const r3B = riwayatBabakPeserta(losers3[1], "Perebutan Juara 3");
    let s3_1 = 0, s3_2 = 0, j3Winner = null;
    const hitungSet3 = (r, isiPeserta) => {
      for (const num of ["1", "2", "3"]) {
        const a = nilaiAspek3(r, `Game ${num} Peserta`);
        const b = nilaiAspek3(r, `Game ${num} Lawan`);
        if (a > 0 && b > 0) {
          if (a > b) { if (isiPeserta) s3_1++; else s3_2++; }
          else if (b > a) { if (isiPeserta) s3_2++; else s3_1++; }
        }
      }
    };
    if (r3A) {
      if (isBuluTangkis3) hitungSet3(r3A, true);
      else s3_1 = riwayatNilaiKunci(r3A).nilai;
    }
    if (r3B) {
      if (isBuluTangkis3) hitungSet3(r3B, false);
      else s3_2 = riwayatNilaiKunci(r3B).nilai;
    }
    if ((r3A || r3B) && s3_1 !== s3_2) {
      const kecil3 = riwayatNilaiKunci(r3A).kecil && riwayatNilaiKunci(r3B).kecil;
      const menang3 = kecil3 ? s3_1 < s3_2 : s3_1 > s3_2;
      j3Winner = menang3 ? losers3[0] : losers3[1];
    }
    // Status khusus (WO/DNS/DNF/DQ/RET) di babak Perebutan Juara 3 → lawan menang
    if (!j3Winner) {
      const statusKalah = (r) => ["WO", "DNS", "DNF", "DQ", "RET"].includes(String(r?.status_khusus || "").toUpperCase());
      if (statusKalah(r3A) && !statusKalah(r3B)) j3Winner = losers3[1];
      else if (statusKalah(r3B) && !statusKalah(r3A)) j3Winner = losers3[0];
    }
    skor3Awal.s1 = s3_1; skor3Awal.s2 = s3_2; skor3Awal.winner = j3Winner;
    skor3Awal.ada = Boolean(r3A || r3B);
    const bukaDrawer3 = () => {
      if (losers3.length !== 2) return;
      bukaDrawer({ p1: losers3[0], p2: losers3[1], winner: j3Winner, s1: s3_1, s2: s3_2 }, "Perebutan Juara 3", 1);
    };

    // ── Final / Perebutan Juara 1: nilai tersimpan babak "Final" ───────────
    const fp1 = finalMatch?.p1 || null;
    const fp2 = finalMatch?.p2 || null;
    const rFA = riwayatBabakPeserta(fp1, "Final");
    const rFB = riwayatBabakPeserta(fp2, "Final");
    let fS1 = 0, fS2 = 0;
    // Pemenang Final: utamakan hasil backend (sudah benar untuk waktu & status khusus)
    let fWinner = finalMatch?.winner || null;
    const hitungSetFinal = (r, isiPeserta) => {
      for (const num of ["1", "2", "3"]) {
        const a = nilaiAspek3(r, `Game ${num} Peserta`);
        const b = nilaiAspek3(r, `Game ${num} Lawan`);
        if (a > 0 && b > 0) {
          if (a > b) { if (isiPeserta) fS1++; else fS2++; }
          else if (b > a) { if (isiPeserta) fS2++; else fS1++; }
        }
      }
    };
    if (rFA) {
      if (isBuluTangkis3) hitungSetFinal(rFA, true);
      else fS1 = riwayatNilaiKunci(rFA).nilai;
    }
    if (rFB) {
      if (isBuluTangkis3) hitungSetFinal(rFB, false);
      else fS2 = riwayatNilaiKunci(rFB).nilai;
    }
    if ((rFA || rFB) && fS1 !== fS2) {
      // Fallback bila backend belum punya winner.
      const kecilF = riwayatNilaiKunci(rFA).kecil && riwayatNilaiKunci(rFB).kecil;
      const menangF = kecilF ? fS1 < fS2 : fS1 > fS2;
      fWinner = menangF ? fp1 : fp2;
    }
    const finalAda = Boolean(rFA || rFB);
    const bukaDrawerFinal = () => {
      if (!fp1 && !fp2) return;
      bukaDrawer({ p1: fp1, p2: fp2, winner: fWinner, s1: fS1, s2: fS2 }, "Final", 1);
    };

    // ── Hasil akhir: kartu + segmen + kartu tengah ─────────────────────────
    return (
      <div style={{ width: fifaDims.W, height: fifaDims.H, position: "relative" }}>
        {SEGS}
        {HEAD}
        {CARDS}
        <div style={{
          position: "absolute", left: finalX, top: finY - CHAMP_H / 2, width: finalW, height: CHAMP_H,
          borderRadius: 12, background: "linear-gradient(180deg, #C9962C 0%, #A87A1C 100%)",
          boxShadow: "0 14px 40px rgba(201,150,44,0.35), inset 0 1px 0 rgba(255,255,255,0.35)",
          display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center",
          gap: 6, padding: "0 14px", textAlign: "center", zIndex: 3,
        }}>
          <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
            <Trophy size={18} color="#5A3E00" />
            <span style={{ fontSize: 15, fontWeight: 900, color: "#3E2A00", letterSpacing: 1.5 }}>JUARA</span>
            <Trophy size={18} color="#5A3E00" />
          </div>
          <div style={{ fontSize: 14.5, fontWeight: 800, color: "#2A1D00", lineHeight: 1.2, overflow: "hidden", textOverflow: "ellipsis" }}>
            {juara ? juara.nama_lengkap : "Belum ditentukan"}
          </div>
          {runnerUp && (
            <div style={{ fontSize: 10.5, fontWeight: 700, color: "rgba(42,29,0,0.75)" }}>
              Runner-up: {runnerUp.nama_lengkap}
            </div>
          )}
        </div>
        {fp1 && fp2 && (
          <div
            onClick={bukaDrawerFinal}
            style={{
              position: "absolute", left: finalX, top: finY - CHAMP_H / 2 - 104, width: finalW, height: 86,
              borderRadius: 10, background: "linear-gradient(180deg, #0E2440 0%, #091A30 100%)",
              border: "1px solid rgba(201,150,44,0.45)", boxShadow: "0 8px 22px rgba(0,0,0,0.45)",
              display: "flex", flexDirection: "column", zIndex: 3, overflow: "hidden", cursor: "pointer",
            }}
          >
            <div style={{
              padding: "5px 12px", fontSize: 9.5, fontWeight: 800, letterSpacing: 1,
              color: "#FFD98A", borderBottom: "1px solid rgba(255,217,138,0.3)",
              display: "flex", alignItems: "center", gap: 6,
            }}>
              <Crown size={11} color="#FFD98A" /> FINAL · PEREBUTAN JUARA 1
              {finalAda && fWinner && (
                <span style={{ marginLeft: "auto", fontSize: 9, fontWeight: 800, color: "#FFD98A", whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>
                  Juara 1: {fWinner.nama_lengkap}
                </span>
              )}
            </div>
            <div style={{ flex: 1, display: "flex", alignItems: "center", justifyContent: "center", gap: 8, padding: "0 10px" }}>
              {[fp1, fp2].map((p, si) => {
                const menangF = fWinner && getIdP(fWinner) === getIdP(p);
                const skorF = si === 0 ? fS1 : fS2;
                return (
                  <span key={si} style={{
                    display: "flex", alignItems: "center", gap: 5, fontSize: 10.5, fontWeight: menangF ? 900 : 700,
                    color: menangF ? "#FFD98A" : "#FFFFFF", whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis", maxWidth: 84,
                  }}>
                    <span style={{
                      flex: "0 0 auto", width: 16, height: 16, borderRadius: 8,
                      background: menangF ? "#C9962C" : "rgba(255,255,255,0.18)", color: menangF ? "#0B1F36" : "#FFF", fontSize: 7.5, fontWeight: 800,
                      display: "flex", alignItems: "center", justifyContent: "center",
                    }}>{inisial(p.nama_lengkap)}</span>
                    {p.nama_lengkap}
                    <span style={{ fontSize: 10, fontWeight: 800, color: menangF ? "#FFD98A" : "rgba(255,255,255,0.75)" }}>
                      {finalAda ? fmtSkor(skorF) : "-"}
                    </span>
                  </span>
                );
              })}
              <span style={{ fontSize: 9, color: "rgba(255,255,255,0.5)", fontWeight: 800 }}>VS</span>
            </div>
          </div>
        )}
        {showThird && (
          <div
            onClick={bukaDrawer3}
            style={{
              position: "absolute", left: finalX, top: finY + CHAMP_H / 2 + 18, width: finalW, height: 86,
              borderRadius: 10, background: "linear-gradient(180deg, #101F36 0%, #0C1930 100%)",
              border: "1px solid rgba(201,150,44,0.4)", boxShadow: "0 8px 22px rgba(0,0,0,0.45)",
              display: "flex", flexDirection: "column", zIndex: 3, overflow: "hidden", cursor: "pointer",
            }}
          >
            <div style={{
              padding: "5px 12px", fontSize: 9.5, fontWeight: 800, letterSpacing: 1,
              color: "#C9962C", borderBottom: "1px solid rgba(201,150,44,0.3)",
              display: "flex", alignItems: "center", gap: 6,
            }}>
              <Medal size={11} color="#C9962C" /> PEREBUTAN JUARA 3
              {skor3Awal.ada && j3Winner && (
                <span style={{ marginLeft: "auto", fontSize: 9, fontWeight: 800, color: "#FFD98A", whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>
                  Juara 3: {j3Winner.nama_lengkap}
                </span>
              )}
            </div>
            <div style={{ flex: 1, display: "flex", alignItems: "center", justifyContent: "center", gap: 8, padding: "0 10px" }}>
              {[losers3[0], losers3[1]].map((p, si) => {
                const menang3 = j3Winner && getIdP(j3Winner) === getIdP(p);
                const skor3 = si === 0 ? s3_1 : s3_2;
                return (
                  <span key={si} style={{
                    display: "flex", alignItems: "center", gap: 5, fontSize: 10.5, fontWeight: menang3 ? 900 : 700,
                    color: menang3 ? "#FFD98A" : "#FFFFFF", whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis", maxWidth: 84,
                  }}>
                    <span style={{
                      flex: "0 0 auto", width: 16, height: 16, borderRadius: 8,
                      background: menang3 ? "#C9962C" : "rgba(255,255,255,0.18)", color: menang3 ? "#0B1F36" : "#FFF", fontSize: 7.5, fontWeight: 800,
                      display: "flex", alignItems: "center", justifyContent: "center",
                    }}>{inisial(p.nama_lengkap)}</span>
                    {p.nama_lengkap}
                    <span style={{ fontSize: 10, fontWeight: 800, color: menang3 ? "#FFD98A" : "rgba(255,255,255,0.75)" }}>
                      {skor3Awal.ada ? fmtSkor(skor3) : "-"}
                    </span>
                  </span>
                );
              })}
              <span style={{ fontSize: 9, color: "rgba(255,255,255,0.5)", fontWeight: 800 }}>VS</span>
            </div>
          </div>
        )}
      </div>
    );
  };

  const renderMatchCard = (m, mIdx, babakMatches) => {
    const rowWin = (p) => p && m.winner && (m.winner._id || m.winner.id) === (p._id || p.id);
    const showScore = typeof m.s1 === "number" && typeof m.s2 === "number";
    return (
      <div key={mIdx} style={{ border: `1px solid ${C.line}`, borderRadius: 8, overflow: "hidden", width: 240, boxShadow: "0 2px 8px rgba(0,0,0,0.04)", background: "#fff", position: "relative" }}>
        {/* Slot peserta 1 */}
        <div style={{ display: "flex", justifyContent: "space-between", padding: "10px 12px", borderBottom: `1px solid ${C.line}`, background: rowWin(m.p1) ? C.goldSoft + "66" : "transparent" }}>
          <span style={{ fontSize: 13, fontWeight: rowWin(m.p1) ? 700 : 500, color: C.ink, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis", flex: 1 }}>
            {m.p1 ? (
              <>
                {m.p1.nama_lengkap}
                {m.isBye && m.p2 == null && rowWin(m.p1) && <span style={{ display: "inline-block", marginLeft: 8, padding: "1px 8px", borderRadius: 10, background: "#f59f0b", color: "#fff", fontSize: 10, fontWeight: 800 }}>BYE</span>}
                
              </>
            ) : m.isBye ? (
              <span style={{ padding: "1px 8px", borderRadius: 10, background: "#e2e8f0", color: "#64748b", fontSize: 10, fontWeight: 800 }}>BYE</span>
            ) : (
              <i style={{ color: C.inkSoft }}>Menunggu lawan</i>
            )}
          </span>
          <span style={{ fontSize: 13, fontWeight: 700 }}>{m.p1 ? (showScore ? fmtSkor(m.s1) : "-") : "-"}</span>
        </div>
        {/* Slot peserta 2 */}
        <div style={{ display: "flex", justifyContent: "space-between", padding: "10px 12px", background: rowWin(m.p2) ? C.goldSoft + "66" : "transparent" }}>
          <span style={{ fontSize: 13, fontWeight: rowWin(m.p2) ? 700 : 500, color: C.ink, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis", flex: 1 }}>
            {m.p2 ? (
              <>
                {m.p2.nama_lengkap}
                {m.isBye && m.p1 == null && rowWin(m.p2) && <span style={{ display: "inline-block", marginLeft: 8, padding: "1px 8px", borderRadius: 10, background: "#f59f0b", color: "#fff", fontSize: 10, fontWeight: 800 }}>BYE</span>}
                
              </>
            ) : m.isBye ? (
              <span style={{ padding: "1px 8px", borderRadius: 10, background: "#e2e8f0", color: "#64748b", fontSize: 10, fontWeight: 800 }}>BYE</span>
            ) : (
              <i style={{ color: C.inkSoft }}>Menunggu lawan</i>
            )}
          </span>
          <span style={{ fontSize: 13, fontWeight: 700 }}>{m.p2 ? (showScore ? fmtSkor(m.s2) : "-") : "-"}</span>
        </div>
        {m.status === "bye" && m.winner && (
          <div style={{ padding: "4px 12px", background: "#fef3c7", color: "#92400e", fontSize: 11, fontWeight: 700, textAlign: "center", display: "flex", flexDirection: "column", gap: 4 }}>
            <span>Otomatis lanjut (BYE)</span>
            {isAdmin && !babakMatches.some(m => m.status === "selesai") && (
              <select 
                style={{ fontSize: 10, padding: 2, borderRadius: 4, border: "1px solid #fcd34d", background: "#fff", color: "#92400e", width: "100%" }}
                value={m.winner._id || m.winner.id}
                onChange={(e) => handleSwapBye(m._id || m.id, e.target.value)}
              >
                {babakMatches.map(bm => {
                  return [bm.p1, bm.p2].map(p => {
                    if (!p) return null;
                    return <option key={p._id || p.id} value={p._id || p.id}>{p.nama_lengkap}</option>;
                  });
                })}
              </select>
            )}
          </div>
        )}
      </div>
    );
  };

  // ── Drawer penilaian juri (klik kartu pertandingan) ──────────────────────
  const nilaiTersimpanDrawer = (p, babakNama) => {
    if (!p) return null;
    const id = getPesertaId(p);
    const src = peserta.find(q => getPesertaId(q) === id);
    const rw = (src && src.riwayat_penilaian) || p.riwayat_penilaian || [];
    const found = rw.find(x => x.babak === babakNama) || null;
    if (!found) return null;
    const out = {};
    (found.nilai_per_aspek || []).forEach(na => { out[na.aspek_id] = na.nilai_raw; });
    if (found.bonus) out.bonus = found.bonus;
    if (found.status_khusus) out.status_khusus = found.status_khusus;
    if (found.catatan_tie_break) out.catatan_tie_break = found.catatan_tie_break;
    return out;
  };
  const bukaDrawer = (m, babakNama, noUrut) => {
    try {
      setNilaiInput(prev => {
        const next = { ...prev };
        const listP = m.peserta || [m.p1, m.p2];
        listP.forEach(p => {
          if (!p) return;
          const id = getPesertaId(p);
          const saved = nilaiTersimpanDrawer(p, babakNama);
          next[id] = saved || {};
        });
        return next;
      });
    } catch (e) {
      console.error("Gagal memuat nilai drawer:", e);
      setNilaiInput(prev => {
        const next = { ...prev };
        (m.peserta || [m.p1, m.p2]).forEach(p => { if (p) next[getPesertaId(p)] = {}; });
        return next;
      });
    }
    setDrawer({ m, bab: babakNama, no: noUrut });
  };
  // Renang: satu "pertandingan" = satu seri berisi 1-8 peserta (aturan lomba
  // renang: seri/heat). Drawer sama seperti match biasa, tapi untuk semua
  // peserta dalam seri tersebut.
  const bukaDrawerSeri = (heat, namaBabak, noLabel) => {
    bukaDrawer({ p1: null, p2: null, peserta: heat }, namaBabak, noLabel);
  };
  // Bulu Tangkis: hanya dropdown yang diisi manual — sistem mengisi skor.
  // "Selesai" → menang 2-0 (21-15, 21-15); lawan otomatis kebalikannya.
  const autoIsiSkorBT = (next, pId, otherId) => {
    if (!otherId) return;
    const isiPasangan = (gameNum, sPeserta, sLawan) => {
      const aspP = aspek.find(x => x.nama_aspek === `Game ${gameNum} Peserta`);
      const aspL = aspek.find(x => x.nama_aspek === `Game ${gameNum} Lawan`);
      if (aspP && aspL) {
        const kp = aspP._id || aspP.id, kl = aspL._id || aspL.id;
        next[pId] = { ...(next[pId] || {}), [kp]: String(sPeserta), [kl]: String(sLawan) };
        next[otherId] = { ...(next[otherId] || {}), [kp]: String(sLawan), [kl]: String(sPeserta) };
      }
    };
    isiPasangan("1", 21, 15);
    isiPasangan("2", 21, 15);
    isiPasangan("3", "", "");
  };
  const handleChangeDrawer = (pId, field, val) => {
    setNilaiInput(prev => {
      const next = { ...prev, [pId]: { ...(prev[pId] || {}), [field]: val } };
      // Status khusus (DNS/DNF/DQ/WO/dll) → nilai-nilai lain peserta otomatis 0:
      // kosongkan semua field non-dropdown agar total tersimpan 0 (semua cabor).
      const aspField = aspekEfektif.find(x => (x._id || x.id) === field);
      if (aspField && aspField.tipe_input === "status_dropdown") {
        const v = String(val || "");
        const statusAktif = v && v !== "Valid" && v !== "Selesai";
        if (statusAktif) {
          const bersih = {};
          for (const [k2, v2] of Object.entries(next[pId] || {})) {
            const a2 = aspekEfektif.find(x => (x._id || x.id) === k2);
            if (a2 && a2.tipe_input === "status_dropdown") bersih[k2] = v2;
          }
          bersih[field] = v;
          next[pId] = bersih;
        } else if (v === "Selesai" && aspekEfektif.some(x => x.nama_aspek === "Game 1 Peserta")) {
          // Bulu Tangkis: "Selesai" + skor masih kosong → isi menang 2-0 otomatis
          // (bisa langsung diedit juri bila perlu).
          const mA = drawer && drawer.m && drawer.m.p1;
          const mB = drawer && drawer.m && drawer.m.p2;
          if (mA && mB) {
            const idA = mA._id || mA.id;
            const idB = mB._id || mB.id;
            const aspG1P = aspekEfektif.find(x => x.nama_aspek === "Game 1 Peserta");
            const kG1P = aspG1P && (aspG1P._id || aspG1P.id);
            const adaSkor = kG1P && (next[pId] || {})[kG1P] && Number((next[pId] || {})[kG1P]) > 0;
            if (!adaSkor) autoIsiSkorBT(next, pId, pId === idA ? idB : idA);
          }
        }
      }
      // Mirror silang HANYA untuk kolom skor berpasangan ("Game X Peserta" ↔
      // "Game X Lawan", mis. Bulu Tangkis) — DROPDOWN TIDAK disalin ke lawan
      // (pilihan status tiap peserta berdiri sendiri). Cabang lain (Atletik,
      // Pencak Silat, dll.) nilai tiap peserta tetap manual satu per satu.
      const asp = aspekEfektif.find(x => (x._id || x.id) === field);
      const fieldIsDropdown = asp && asp.tipe_input === "status_dropdown";
      const adaPolaPesertaLawan = aspekEfektif.some(a => a.nama_aspek && a.nama_aspek.includes(" Peserta"));
      if (drawer && drawer.m && adaPolaPesertaLawan && !fieldIsDropdown) {
        const a = drawer.m.p1, b = drawer.m.p2;
        if (a && b) {
          const idA = a._id || a.id;
          const idB = b._id || b.id;
          const otherId = pId === idA ? idB : (pId === idB ? idA : null);
          if (otherId) {
            let targetKey = field;
            const nama = asp ? String(asp.nama_aspek || "") : "";
            if (nama.includes("Peserta")) {
              const lawanAsp = aspekEfektif.find(x => String(x.nama_aspek || "") === nama.replace("Peserta", "Lawan"));
              if (lawanAsp) targetKey = lawanAsp._id || lawanAsp.id;
            } else if (nama.includes("Lawan")) {
              const pesertaAsp = aspekEfektif.find(x => String(x.nama_aspek || "") === nama.replace("Lawan", "Peserta"));
              if (pesertaAsp) targetKey = pesertaAsp._id || pesertaAsp.id;
            }
            next[otherId] = { ...(next[otherId] || {}), [targetKey]: val };
          }
        }
      }
      return next;
    });
  };
  const parseWaktuLokal = (str) => {
    if (typeof str !== "string" || !str.trim()) return 0;
    const parts = String(str).trim().split(":").map(x => {
      const n = parseFloat(x);
      return isFinite(n) ? n : 0;
    });
    let total = 0;
    parts.forEach((v, i) => { total += v * Math.pow(60, parts.length - 1 - i); });
    return total;
  };
  const hitungTotalDrawer = (pId) => {
    const raw = nilaiInput[pId] || {};
    let total = 0;
    let allZeroBobot = true;
    const numericValues = [];
    for (const a of aspekEfektif) {
      const key = a._id || a.id;
      const val = raw[key];
      if (val === undefined || val === null || val === "") continue;
      let n = 0;
      if (a.tipe_input === "waktu") n = parseWaktuLokal(String(val));
      else if (a.tipe_input === "angka") n = parseFloat(val) || 0;
      else continue;
      numericValues.push(n);
      if (a.bobot_persen > 0) { total += n * a.bobot_persen / 100; allZeroBobot = false; }
    }
    if (allZeroBobot && numericValues.length > 0) {
      // Bulu Tangkis: skor = jumlah set yang DIMENANGKAN (1-0, 2-0, 2-1, ...),
      // bukan jumlahan skor. Bandingkan "Game X Peserta" vs "Game X Lawan".
      const isBuluTangkis = aspek.some(a => a.nama_aspek === "Game 1 Peserta");
      if (isBuluTangkis) {
        let gameWins = 0;
        for (const gameNum of ["1", "2", "3"]) {
          const aspPeserta = aspek.find(a => a.nama_aspek === `Game ${gameNum} Peserta`);
          const aspLawan = aspek.find(a => a.nama_aspek === `Game ${gameNum} Lawan`);
          if (aspPeserta && aspLawan) {
            const skorP = parseFloat(raw[aspPeserta._id || aspPeserta.id] || 0);
            const skorL = parseFloat(raw[aspLawan._id || aspLawan.id] || 0);
            if (skorP > 0 && skorP > skorL) gameWins++;
          }
        }
        total = gameWins;
      } else {
        total = numericValues.reduce((a, b) => a + b, 0) / numericValues.length;
      }
    }
    // Senam (individual): total = jumlah langsung semua input, tanpa pembobotan
    if (isLangsung && !allZeroBobot && numericValues.length > 0) {
      total = numericValues.reduce((a, b) => a + b, 0);
    }
    return total;
  };
  const simpanNilaiDrawer = async (p) => {
    if (!drawer || !p) return;
    const pId = getPesertaId(p);
    if (!pId) {
      alert("ID peserta tidak ditemukan, nilai belum bisa disimpan.");
      return;
    }
    if (modePratinjau16) {
      alert("Mode pratinjau: penyimpanan nilai dinonaktifkan (data contoh).");
      return;
    }
    setMenyimpanDrawer(pId);
    try {
      const raw = { ...(nilaiInput[pId] || {}) };
      for (const a of aspekEfektif) {
        if (a.tipe_input === "status_dropdown" && !raw[(a._id || a.id)] && a.opsi_dropdown && a.opsi_dropdown.length > 0) {
          raw[(a._id || a.id)] = a.opsi_dropdown[0];
        }
      }
      let statusKhusus = "";
      const stkRaw = raw.status_khusus;
      if (stkRaw && stkRaw !== "Normal" && stkRaw !== "Valid" && stkRaw !== "Selesai") {
        statusKhusus = stkRaw;
      }
      for (const a of aspekEfektif) {
        if (a.tipe_input === "status_dropdown") {
          const dv = raw[(a._id || a.id)] || "";
          if (dv && dv !== "Valid" && dv !== "Selesai") statusKhusus = dv;
        }
      }
      // Bulu Tangkis: bila status "Selesai" dan skor belum ada → isi otomatis
      // menang 2-0 (21-15) supaya juri cukup memilih dropdown saja.
      const isBTSimpan = aspekEfektif.some(x => x.nama_aspek === "Game 1 Peserta");
      if (isBTSimpan && !statusKhusus) {
        const aspP1 = aspekEfektif.find(x => x.nama_aspek === "Game 1 Peserta");
        const adaSkor = aspP1 && raw[(aspP1._id || aspP1.id)] && Number(raw[(aspP1._id || aspP1.id)]) > 0;
        if (!adaSkor) {
          const mA = drawer.m && drawer.m.p1;
          const mB = drawer.m && drawer.m.p2;
          if (mA && mB) {
            const idA = mA._id || mA.id;
            const idB = mB._id || mB.id;
            autoIsiSkorBT(raw, pId, pId === idA ? idB : idA);
          }
        }
      }
      const payload = {
        babak: drawer.bab,
        nilai_per_aspek: aspek.map(a => ({
          aspek_id: (a._id || a.id),
          nilai_raw: statusKhusus
            ? "0"
            : (a.tipe_input === "angka" ? Number(raw[(a._id || a.id)] || 0) : String(raw[(a._id || a.id)] || ""))
        })),
        bonus: Number(raw.bonus || 0),
        status_khusus: statusKhusus,
        catatan_tie_break: raw.catatan_tie_break || "",
        catatan: ""
      };
      await api(`/juri/penilaian/${pId}`, {
        method: "POST",
        body: JSON.stringify(payload),
        headers: { "Content-Type": "application/json" }
      });
      const pertandinganRefresh = isAdmin ? `/admin/pertandingan?cabang_lomba_id=${filterCabang}` : `/juri/pertandingan?cabang_lomba_id=${filterCabang}&view=bagan`;
      const [tData, pData] = await Promise.all([
        api(pertandinganRefresh),
        api(`/juri/penilaian?cabang_lomba_id=${filterCabang}`)
      ]);
      setPertandingan(extractList(tData));
      setPeserta(extractList(pData));
    } catch (e) {
      alert("Gagal: " + e.message);
    } finally {
      setMenyimpanDrawer(null);
    }
  };

  return (
    <div>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 24, flexWrap: "wrap", gap: 12 }}>
        <div>          <h2 style={{ fontSize: 24, fontWeight: 700, color: C.navyDeep }}>Bagan Turnamen <span style={{ fontSize: 11, fontWeight: 800, color: "#fff", background: "#0F4A8A", padding: "3px 9px", borderRadius: 999, verticalAlign: "middle" }}>v3-kotak</span></h2>
          <p style={{ color: C.inkSoft, fontSize: 14, marginTop: 4 }}>
            {isRenang
              ? "Sistem seri renang — klik kartu seri (atau tombol NILAI) untuk menilai waktu & status peserta."
              : (isBaganCabang
                ? "Sistem gugur single-elimination. Slot BYE otomatis dimajukan tanpa bertanding."
                : "Cabang ini tidak memakai bagan gugur — memakai sistem ranking waktu/nilai.")}
          </p>
        </div>
        <div style={{ display: "flex", gap: 12, alignItems: "center", flexWrap: "wrap" }}>
          <Card style={{ padding: "8px 16px", display: "flex", alignItems: "center", gap: 8 }}>
            <span style={{ fontSize: 13, fontWeight: 600, color: C.inkSoft }}>Cabang Olahraga:</span>
            <select value={filterCabang} onChange={e => setFilterCabang(e.target.value)} style={{ padding: "6px", border: "none", outline: "none", fontWeight: 700, background: "transparent" }}>
              {cabang.map(c => <option key={c._id} value={c._id}>{c.nama_cabang}</option>)}
            </select>
          </Card>
          {isBaganCabang && isAdmin && (
            <>
              <select value={seedMode} onChange={e => setSeedMode(e.target.value)} style={{ padding: "8px 12px", borderRadius: 8, border: `1px solid ${C.line}`, fontWeight: 600 }}>
                <option value="abjad">Seeding Abjad (unggulan)</option>
                <option value="acak">Seeding Acak</option>
              </select>
              <PrimaryButton onClick={handleGenerate} disabled={mengenerate || adaSelesai} title={adaSelesai ? "Tidak bisa di-generate ulang: sudah ada pertandingan selesai" : "Generate / ulangi bagan"}>
                {mengenerate ? <Loader2 size={15} className="spin" /> : "Generate Bagan"}
              </PrimaryButton>
            </>
          )}
        </div>
      </div>

      {infoGenerate && (
        <div style={{ padding: 14, borderRadius: 10, background: "#eef4fb", border: `1px solid #c9dcf0`, color: C.navy, fontSize: 13, marginBottom: 20 }}>
          {infoGenerate}
        </div>
      )}
      {adaSelesai && (
        <div style={{ padding: 12, borderRadius: 10, background: "#fdf3f3", border: "1px solid #f5c6c6", color: "#b91c1c", fontSize: 12.5, marginBottom: 20 }}>
          Ada pertandingan yang sudah selesai — bagan dikunci agar tidak berubah di tengah turnamen.
        </div>
      )}

      {memuat && <MuatData />}
      {error && <PesanError pesan={error} onCoba={() => window.location.reload()} />}
      {!memuat && !error && (
        <Card style={{ padding: 24, overflowX: "auto", minHeight: 400 }}>
          {isLangsung ? (
            <div style={{ textAlign: "center", color: C.inkSoft, marginTop: 60 }}>
              <GitMerge size={48} color={C.line} style={{ marginBottom: 12 }} />
              <p>{namaCabangAktif || "Cabang ini"} tidak memakai bagan lawan-melawan. Hasil ditentukan dari ranking waktu/nilai di menu Perhitungan Nilai.</p>
            </div>
          ) : isBaganCabang && peserta.length === 1 && !modePratinjau16 ? (
            <div style={{ textAlign: "center", color: C.inkSoft, marginTop: 60 }}>
              <Trophy size={48} color={C.gold} style={{ marginBottom: 12 }} />
              <p style={{ fontWeight: 700, color: C.ink }}>Hanya 1 peserta VALID di cabang ini.</p>
              <p>Peserta otomatis menjadi Juara 1 tanpa bagan pertandingan.</p>
            </div>
          ) : tampilBagan.length === 0 ? (
            <div style={{ textAlign: "center", color: C.inkSoft, marginTop: 60 }}>
              <GitMerge size={48} color={C.line} style={{ marginBottom: 12 }} />
              <p>Belum ada data pertandingan untuk cabang ini.</p>
              {isBaganCabang && isAdmin && <p style={{ fontSize: 13 }}>Klik tombol "Generate Bagan" untuk membuat bagan dari peserta VALID.</p>}
            </div>
          ) : (isBaganCabang || modePratinjau16 || isRenang) ? (
            <>
              {modePratinjau16 && (
                <div style={{ padding: "10px 14px", borderRadius: 10, background: "#FDF6E7", border: "1px solid #E8D08D", color: "#7A5C12", fontSize: 13, marginBottom: 16 }}>
                  Mode pratinjau: bagan contoh 16 peserta (8 kiri · 8 kanan) — data tidak disimpan ke server.
                </div>
              )}
              <div style={{ position: "relative" }}>
                <div style={{ display: "flex", justifyContent: "flex-end", alignItems: "center", gap: 8, marginBottom: 8 }}>
                  <span style={{ fontSize: 11, color: C.inkSoft, fontWeight: 700 }}>Zoom</span>
                  <button onClick={() => setZoom(z => Math.max(0.4, +(z - 0.1).toFixed(2)))} style={{ width: 28, height: 28, borderRadius: 8, border: `1px solid ${C.line}`, background: "#fff", cursor: "pointer", fontWeight: 800, fontSize: 14 }} title="Perkecil">−</button>
                  <span style={{ fontSize: 12, fontWeight: 800, color: C.navy, minWidth: 44, textAlign: "center" }}>{Math.round(zoom * 100)}%</span>
                  <button onClick={() => setZoom(z => Math.min(1.5, +(z + 0.1).toFixed(2)))} style={{ width: 28, height: 28, borderRadius: 8, border: `1px solid ${C.line}`, background: "#fff", cursor: "pointer", fontWeight: 800, fontSize: 14 }} title="Perbesar">+</button>
                  {modePratinjau16 && (
                    <button onClick={() => setModePratinjau16(false)} style={{ padding: "6px 12px", borderRadius: 8, border: "1px solid #E8D08D", background: "#FDF6E7", color: "#7A5C12", fontSize: 12, fontWeight: 700, cursor: "pointer" }}>
                      Kembali data asli
                    </button>
                  )}
                </div>
                <div ref={scrollRef} onScroll={updateScrollShadow} style={{ overflowX: "auto", overflowY: "hidden", paddingBottom: 8 }}>
                  <div style={{ width: (isRenang ? seriDims.W : fifaDims.W) * zoom, height: (isRenang ? seriDims.H : fifaDims.H) * zoom }}>
                    <div style={{ transform: `scale(${zoom})`, transformOrigin: "0 0", width: isRenang ? seriDims.W : fifaDims.W, height: isRenang ? seriDims.H : fifaDims.H }}>
                      {isRenang ? renderSeriFifa(tampilBagan) : renderBaganFifa(tampilBagan)}
                    </div>
                  </div>
                </div>
                {shadowKiri && (
                  <div style={{ position: "absolute", left: 0, top: 42, bottom: 6, width: 42, pointerEvents: "none", background: "linear-gradient(to right, rgba(241,245,249,0.95), rgba(241,245,249,0))" }} />
                )}
                {shadowKanan && (
                  <div style={{ position: "absolute", right: 0, top: 42, bottom: 6, width: 42, pointerEvents: "none", background: "linear-gradient(to left, rgba(241,245,249,0.95), rgba(241,245,249,0))" }} />
                )}
              </div>
            </>
          ) : (
            <div style={{ display: "flex", gap: 40, minWidth: "max-content" }}>
              {bagan.map((b, idx) => {
                const info = infoKolomBabak(b);
                return (
                <div key={idx} style={{ display: "flex", flexDirection: "column", gap: 24 }}>
                  <h3 style={{ fontSize: 15, fontWeight: 700, color: C.ink, textAlign: "center", marginBottom: 12, borderBottom: `2px solid ${C.navy}`, paddingBottom: 8 }}>
                    {b.namaBabak}
                    <div style={{ fontSize: 11.5, fontWeight: 600, color: C.inkSoft, marginTop: 4, borderBottom: "none", paddingBottom: 0 }}>
                      {info.peserta} peserta · {info.pertandingan} pertandingan
                      {info.bye > 0 && <span style={{ color: "#b45309", fontWeight: 700 }}> · {info.bye} BYE</span>}
                    </div>
                  </h3>
                  {b.heats ? (
                    // Renang: satu kartu per seri (pemenang waktu terbaik lanjut)
                    b.heats.map((heat, hi) => {
                      const nilaiTersimpan = heat
                        .map(p => ({ p, t: waktuBabak(p, b.namaBabak) }))
                        .filter(x => x.t !== null);
                      const terbaik = nilaiTersimpan.length > 0
                        ? nilaiTersimpan.reduce((a, c) => (c.t < a.t ? c : a))
                        : null;
                      return (
                        <div key={hi} onClick={() => bukaDrawerSeri(heat, b.namaBabak, hi + 1)} title="Klik untuk menilai seri (pertandingan)" style={{ border: `1px solid ${C.line}`, borderRadius: 8, overflow: "hidden", width: 280, boxShadow: "0 2px 8px rgba(0,0,0,0.04)", background: "#fff", cursor: "pointer" }}>
                          <div style={{ padding: "8px 12px", background: C.paper, borderBottom: `1px solid ${C.line}`, fontSize: 12, fontWeight: 700, color: C.navyDeep, display: "flex", justifyContent: "space-between", alignItems: "center" }}>
                            <span>Seri {hi + 1} · {heat.length} peserta</span>
                            <span style={{ padding: "1px 8px", borderRadius: 10, background: C.navy, color: "#fff", fontSize: 10, fontWeight: 700 }}>NILAI</span>
                          </div>
                          {heat.map(p => {
                            const t = waktuBabak(p, b.namaBabak);
                            const menang = terbaik && terbaik.p._id === p._id;
                            return (
                              <div key={p._id} style={{ display: "flex", justifyContent: "space-between", padding: "9px 12px", borderBottom: `1px solid ${C.line}`, background: menang ? C.goldSoft + "44" : "transparent" }}>
                                <span style={{ fontSize: 13, fontWeight: menang ? 700 : 500, color: C.ink, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis", flex: 1 }}>
                                  {p.nama_lengkap}
                                  {menang && <span style={{ display: "inline-block", marginLeft: 8, padding: "1px 8px", borderRadius: 10, background: C.navy, color: "#fff", fontSize: 10, fontWeight: 700 }}>LANJUT</span>}
                                </span>
                                <span style={{ fontSize: 13, fontWeight: 700, marginLeft: 8 }}>{t !== null ? fmtSkor(t) : "—"}</span>
                              </div>
                            );
                          })}
                        </div>
                      );
                    })
                  ) : (
                    b.matches.map((m, mIdx) => renderMatchCard(m, mIdx, b.matches))
                  )}
                </div>
                );
              })}
            </div>
          )}
        </Card>
      )}

      {drawer && (
        <div style={{ position: "fixed", inset: 0, background: "rgba(8,17,32,0.55)", zIndex: 1200, display: "flex", justifyContent: "flex-end", backdropFilter: "blur(2px)" }} onClick={() => setDrawer(null)}>
          <div onClick={e => e.stopPropagation()} style={{ width: drawer.m.peserta ? "min(560px, 100vw)" : "min(480px, 100vw)", height: "100%", background: C.paper, boxShadow: "-10px 0 44px rgba(0,0,0,0.35)", display: "flex", flexDirection: "column", overflow: "hidden" }}>
            <div style={{ background: `linear-gradient(160deg, ${C.navyDeep} 0%, ${C.navy} 60%, #1A3157 100%)`, padding: "18px 20px", color: "#fff", display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: 12 }}>
              <div>
                <div style={{ fontSize: 10.5, fontWeight: 800, letterSpacing: 1.5, color: "rgba(255,255,255,0.65)" }}>PENILAIAN JURI</div>
                <div style={{ fontSize: 16, fontWeight: 800, marginTop: 4 }}>{drawer.bab} · {drawer.m.peserta ? "Seri" : "Pertandingan"} {drawer.no}</div>
              </div>
              <button onClick={() => setDrawer(null)} style={{ background: "rgba(255,255,255,0.12)", border: "none", color: "#fff", width: 32, height: 32, borderRadius: 8, cursor: "pointer", display: "flex", alignItems: "center", justifyContent: "center" }}>
                <X size={16} />
              </button>
            </div>
            <div style={{ flex: 1, overflowY: "auto", padding: 16, display: "flex", flexDirection: "column", gap: 12, background: "linear-gradient(180deg, #0E1F36 0%, #152A45 100%)" }}>
              <div style={{ padding: "9px 12px", borderRadius: 8, background: "rgba(201,150,44,0.12)", border: "1px solid rgba(201,150,44,0.30)", fontSize: 11.5, color: "#FFD98A", fontWeight: 600 }}>
                {drawer.m.peserta
                  ? "Isi nilai masing-masing peserta di seri ini secara terpisah — tidak ada penyalinan otomatis antar peserta. Waktu terbaik per seri otomatis lanjut ke babak berikutnya (perhatikan status DNS/DNF tidak ikut diurutkan)."
                  : (aspekEfektif.some(a => a.nama_aspek === "Game 1 Peserta")
                    ? `Isi skor Game di salah satu peserta — otomatis disalin SILANG ke kartu lawan. Pilih "Selesai" saat kolom kosong = otomatis 2-0 (21-15); DQ/WO/RET = kalah, nilai 0.`
                    : (aspekEfektif.some(a => a.nama_aspek && a.nama_aspek.includes(" Peserta"))
                      ? `Isi skor di salah satu peserta saja — skor otomatis disalin SILANG ke kartu lawan ("Game X Peserta" ↔ "Game X Lawan").`
                      : "Isi nilai masing-masing peserta secara terpisah (satu per satu) — tidak ada penyalinan otomatis ke lawan."))}
              </div>
              {(Array.isArray(drawer.m.peserta) ? drawer.m.peserta : [drawer.m.p1, drawer.m.p2]).map((p, si) => {
                if (!p) {
                  return (
                    <div key={"bye" + si} style={{ border: `2px dashed ${C.line}`, borderRadius: 10, padding: 22, textAlign: "center", background: "#f8fafc" }}>
                      <div style={{ fontSize: 13, fontWeight: 800, color: "#cbd5e1" }}>SLOT KOSONG</div>
                      <div style={{ fontSize: 12, color: C.inkSoft, marginTop: 4 }}>Tidak ada lawan — otomatis BYE, peserta langsung lanjut.</div>
                    </div>
                  );
                }
                const pId = getPesertaId(p);
                const savedFromRiwayat = nilaiTersimpanDrawer(p, drawer.bab);
                const saved = Boolean(savedFromRiwayat) ||
                  (!drawer.m.peserta && typeof (si === 0 ? drawer.m.s1 : drawer.m.s2) === "number" && Boolean(drawer.m.winner));
                const preview = hitungTotalDrawer(pId);
                const adaInput = Object.values(nilaiInput[pId] || {}).some(v => v !== "" && v !== undefined && v !== null);
                const statusKhususAktif = (() => {
                  const inp = nilaiInput[pId] || {};
                  const stk = inp.status_khusus;
                  if (stk && stk !== "Normal" && stk !== "Valid" && stk !== "Selesai") return stk;
                  for (const a of aspekEfektif) {
                    if (a.tipe_input === "status_dropdown") {
                      const v = inp[a._id || a.id];
                      if (v && v !== "Valid" && v !== "Selesai") return v;
                    }
                  }
                  return "";
                })();
                const isWaktuModeD = aspekEfektif.some(a => a.tipe_input === "waktu");
                const isBuluTangkisD = aspekEfektif.some(a => a.nama_aspek === "Game 1 Peserta");
                const displayNumD = (num, rawIn) => {
                  if (isWaktuModeD) return fmtSkor(num);
                  if (isBuluTangkisD) return formatBuluTangkis(p, rawIn, aspekEfektif);
                  return Number(num || 0).toFixed(2);
                };
                const nilaiTampilD = statusKhususAktif
                  ? statusKhususAktif
                  : preview >= 0
                    ? displayNumD(preview, nilaiInput[pId] || {})
                    : "-";
                const toneD = statusKhususAktif ? C.tidakValid : (saved ? C.navy : adaInput ? C.gold : C.navy);
                const schoolNameD = p.sekolah?.nama_sekolah || p.asal_sekolah || "Sekolah belum tersedia";
                const inputDrawerStyle = {
                  width: "100%",
                  minHeight: 36,
                  padding: "8px 10px",
                  border: `1px solid ${C.line}`,
                  borderRadius: 8,
                  background: "#fff",
                  color: C.ink,
                  fontSize: 13,
                  fontFamily: "inherit",
                  outline: "none",
                  boxSizing: "border-box",
                };
                const renderInputDrawer = (a) => {
                  const key = a._id || a.id;
                  const val = (nilaiInput[pId] || {})[key] ?? "";
                  const cb = (e) => handleChangeDrawer(pId, key, e.target.value);
                  if (a.tipe_input === "waktu") {
                    return <input type="text" placeholder="mm:ss.ms" value={val} onChange={cb} style={inputDrawerStyle} />;
                  }
                  if (a.tipe_input === "status_dropdown") {
                    return (
                      <select value={val} onChange={cb} style={{ ...inputDrawerStyle, cursor: "pointer" }}>
                        <option value="">- Pilih -</option>
                        {a.opsi_dropdown?.map(o => <option key={o} value={o}>{o}</option>)}
                      </select>
                    );
                  }
                  if (a.tipe_input === "teks") {
                    return <input type="text" placeholder={a.indikator || "Ketik di sini..."} value={val} onChange={cb} style={inputDrawerStyle} />;
                  }
                  return <input type="number" step="0.01" value={val} onChange={cb} style={inputDrawerStyle} />;
                };
                return (
                  <div key={pId || ("idx"+si)} style={{ background: "#fff", border: `1px solid ${C.line}`, borderRadius: 10, overflow: "hidden", boxShadow: "0 6px 18px rgba(0,0,0,0.28)", marginBottom: 10, flexShrink: 0 }}>
                    <div style={{ padding: "13px 16px", borderBottom: `1px solid ${C.line}`, display: "flex", justifyContent: "space-between", gap: 12, alignItems: "flex-start", background: "#F8FAFC" }}>
                      <div style={{ minWidth: 0 }}>
                        <div style={{ fontSize: 14.5, fontWeight: 800, color: C.ink, lineHeight: 1.3, overflow: "hidden", textOverflow: "ellipsis" }}>
                          {p.nama_lengkap}
                        </div>
                        <div style={{ fontSize: 12, color: C.inkSoft, marginTop: 3, lineHeight: 1.3, overflow: "hidden", textOverflow: "ellipsis" }}>
                          {schoolNameD}
                        </div>
                      </div>
                      <span style={{
                        flex: "0 0 auto",
                        borderRadius: 999,
                        padding: "4px 10px",
                        fontSize: 11,
                        fontWeight: 800,
                        color: saved ? C.valid : C.inkSoft,
                        background: saved ? C.valid + "14" : "#fff",
                        border: `1px solid ${saved ? C.valid + "35" : C.line}`,
                      }}>
                        {saved ? "Tersimpan" : "Belum dinilai"}
                      </span>
                    </div>
                    <div style={{ padding: 16, display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(180px, 1fr))", gap: 12 }}>
                      {aspekEfektif.filter(a => a.nama_aspek !== "Lawan (Nama/Sekolah)").map(a => (
                        <label key={a._id || a.id} style={{ display: "flex", flexDirection: "column", gap: 6 }}>
                          <span style={{ fontSize: 12, color: C.inkSoft, fontWeight: 700, lineHeight: 1.3 }}>
                            {a.nama_aspek}
                            {a.bobot_persen > 0 ? (
                              <span style={{ marginLeft: 6, color: C.navy, fontWeight: 800 }}>{a.bobot_persen}%</span>
                            ) : null}
                          </span>
                          {renderInputDrawer(a)}
                        </label>
                      ))}
                      {aspekEfektif.length === 0 && (
                        <div style={{ gridColumn: "1 / -1", padding: 10, borderRadius: 8, background: "#F8FAFC", border: `1px dashed ${C.line}`, color: C.inkSoft, fontSize: 12, fontWeight: 700 }}>
                          Belum ada aspek penilaian untuk cabang ini.
                        </div>
                      )}
                    </div>
                    <div style={{ padding: "12px 16px", borderTop: `1px solid ${C.line}`, background: "#F8FAFC", display: "flex", justifyContent: "space-between", alignItems: "center", gap: 12 }}>
                      <div>
                        <div style={{ fontSize: 11, color: C.inkSoft, fontWeight: 800, textTransform: "uppercase" }}>{isWaktuModeD ? "Total Waktu" : isBuluTangkisD ? "Skor Kemenangan" : "Total Nilai"}</div>
                        <div style={{ fontSize: 20, fontWeight: 900, color: toneD, letterSpacing: 0 }}>
                          {nilaiTampilD}
                        </div>
                      </div>
                      <button
                        onClick={() => simpanNilaiDrawer(p)}
                        disabled={menyimpanDrawer === pId}
                        style={{
                          padding: "9px 16px",
                          borderRadius: 8,
                          background: C.navy,
                          color: "#fff",
                          border: "none",
                          fontSize: 13,
                          fontWeight: 800,
                          cursor: "pointer",
                          display: "inline-flex",
                          alignItems: "center",
                          gap: 7,
                          opacity: menyimpanDrawer === pId ? 0.7 : 1,
                        }}
                      >
                        {menyimpanDrawer === pId ? <Loader2 size={14} className="spin" /> : <CheckCircle2 size={14} />}
                        {menyimpanDrawer === pId ? "Menyimpan..." : "Simpan Nilai"}
                      </button>
                    </div>
                  </div>
                );
              })}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}







