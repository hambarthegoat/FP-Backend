-- Skema awal Modul 4 Berita Acara Sprint Review (proposal bagian E2).

CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    nama          TEXT NOT NULL,
    role          TEXT NOT NULL CHECK (role IN ('mahasiswa', 'dosen', 'mitra', 'koordinator')),
    nrp           TEXT UNIQUE,
    kode_dosen    TEXT UNIQUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (email = lower(email)),
    CHECK ((role = 'mahasiswa') = (nrp IS NOT NULL)),
    CHECK ((role = 'dosen') = (kode_dosen IS NOT NULL))
);

CREATE TABLE kelompok (
    kode_kelompok         TEXT PRIMARY KEY,
    nama                  TEXT NOT NULL,
    kode_proyek           TEXT NOT NULL,
    nama_proyek           TEXT NOT NULL,
    mitra_perusahaan      TEXT,
    mentor_industri       TEXT,
    pembimbing_kode_dosen TEXT NOT NULL REFERENCES users (kode_dosen),
    mitra_user_id         UUID REFERENCES users (id),
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_kelompok_pembimbing ON kelompok (pembimbing_kode_dosen);
CREATE INDEX idx_kelompok_mitra ON kelompok (mitra_user_id);

-- Satu mahasiswa hanya tergabung di satu kelompok.
CREATE TABLE anggota_kelompok (
    kode_kelompok TEXT NOT NULL REFERENCES kelompok (kode_kelompok) ON DELETE CASCADE,
    nrp           TEXT NOT NULL UNIQUE REFERENCES users (nrp),
    nama          TEXT NOT NULL,
    PRIMARY KEY (kode_kelompok, nrp)
);

CREATE TABLE sprint_review (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kode_kelompok     TEXT NOT NULL REFERENCES kelompok (kode_kelompok),
    nomor             INT NOT NULL CHECK (nomor >= 1),
    mulai             TIMESTAMPTZ NOT NULL,
    selesai           TIMESTAMPTZ NOT NULL,
    tempat_atau_tautan TEXT NOT NULL,
    created_by        UUID NOT NULL REFERENCES users (id),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (selesai > mulai),
    UNIQUE (kode_kelompok, nomor)
);

CREATE TABLE berita_acara (
    id                        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sprint_review_id          UUID NOT NULL UNIQUE REFERENCES sprint_review (id),
    status                    TEXT NOT NULL DEFAULT 'draf'
                              CHECK (status IN ('draf', 'diajukan', 'disetujui', 'perlu_revisi')),
    versi                     INT NOT NULL DEFAULT 1 CHECK (versi >= 1),
    draft_version             INT NOT NULL DEFAULT 1 CHECK (draft_version >= 1),
    agenda                    TEXT NOT NULL DEFAULT '',
    ringkasan_capaian         TEXT NOT NULL DEFAULT '',
    kendala                   TEXT NOT NULL DEFAULT '',
    demo_yang_diperlihatkan   TEXT NOT NULL DEFAULT '',
    tautan_bukti              TEXT NOT NULL DEFAULT '',
    umpan_balik_pembimbing    TEXT NOT NULL DEFAULT '',
    umpan_balik_mitra         TEXT NOT NULL DEFAULT '',
    keputusan                 TEXT NOT NULL DEFAULT '',
    rencana_sprint_berikutnya TEXT NOT NULL DEFAULT '',
    notulis_nrp               TEXT REFERENCES users (nrp),
    disetujui_oleh            UUID REFERENCES users (id),
    disetujui_pada            TIMESTAMPTZ,
    sha256_hash               TEXT,
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_berita_acara_status ON berita_acara (status);

CREATE TABLE kehadiran (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    berita_acara_id   UUID NOT NULL REFERENCES berita_acara (id) ON DELETE CASCADE,
    tipe_peserta      TEXT NOT NULL CHECK (tipe_peserta IN ('anggota', 'pembimbing', 'mitra', 'asdos', 'tamu')),
    peserta_identitas TEXT,
    nama_peserta      TEXT NOT NULL,
    mewakili          TEXT CHECK (mewakili IN ('pembimbing', 'mitra')),
    hadir             BOOLEAN NOT NULL,
    keterangan        TEXT,
    CHECK (hadir = TRUE OR (keterangan IS NOT NULL AND length(trim(keterangan)) > 0)),
    -- mewakili hanya (dan wajib) diisi untuk asdos.
    CHECK ((tipe_peserta = 'asdos') = (mewakili IS NOT NULL))
);
CREATE INDEX idx_kehadiran_ba ON kehadiran (berita_acara_id);

CREATE TABLE progres_anggota (
    berita_acara_id UUID NOT NULL REFERENCES berita_acara (id) ON DELETE CASCADE,
    nrp             TEXT NOT NULL REFERENCES users (nrp),
    task_selesai    TEXT NOT NULL DEFAULT '',
    task_rencana    TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (berita_acara_id, nrp)
);

CREATE TABLE tindak_lanjut (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    berita_acara_id         UUID NOT NULL REFERENCES berita_acara (id) ON DELETE CASCADE,
    deskripsi               TEXT NOT NULL,
    penanggung_jawab_nrp    TEXT NOT NULL REFERENCES users (nrp),
    tenggat                 DATE NOT NULL,
    status                  TEXT NOT NULL DEFAULT 'terbuka' CHECK (status IN ('terbuka', 'selesai', 'dibatalkan')),
    catatan_status          TEXT,
    ditinjau_pada_review_id UUID REFERENCES sprint_review (id),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_tindak_lanjut_ba ON tindak_lanjut (berita_acara_id);
CREATE INDEX idx_tindak_lanjut_status_tenggat ON tindak_lanjut (status, tenggat);

CREATE TABLE versi_berita_acara (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    berita_acara_id UUID NOT NULL REFERENCES berita_acara (id),
    versi           INT NOT NULL CHECK (versi >= 1),
    snapshot_json   JSONB NOT NULL,
    diajukan_oleh   UUID NOT NULL REFERENCES users (id),
    diajukan_pada   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (berita_acara_id, versi)
);

CREATE TABLE riwayat_berita_acara (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    berita_acara_id UUID NOT NULL REFERENCES berita_acara (id),
    waktu           TIMESTAMPTZ NOT NULL DEFAULT now(),
    oleh_user_id    UUID NOT NULL REFERENCES users (id),
    dari_status     TEXT,
    ke_status       TEXT NOT NULL,
    alasan          TEXT
);
CREATE INDEX idx_riwayat_ba_waktu ON riwayat_berita_acara (berita_acara_id, waktu);

CREATE TABLE notifikasi (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    idempotency_key TEXT NOT NULL UNIQUE,
    target_user_id  UUID NOT NULL REFERENCES users (id),
    kode_kelompok   TEXT NOT NULL REFERENCES kelompok (kode_kelompok),
    tipe            TEXT NOT NULL CHECK (tipe IN ('BA_BELUM_DIBUAT', 'BA_BELUM_DITANGGAPI', 'TINDAK_LANJUT_JATUH_TEMPO')),
    pesan           TEXT NOT NULL,
    sudah_dibaca    BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_notifikasi_target ON notifikasi (target_user_id, created_at DESC);

-- Arsip versi dan riwayat status tidak boleh diubah atau dihapus (immutable / append-only).
CREATE FUNCTION tolak_perubahan() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'tabel % hanya boleh ditambah, tidak boleh diubah atau dihapus', TG_TABLE_NAME;
END;
$$;

CREATE TRIGGER versi_berita_acara_immutable
    BEFORE UPDATE OR DELETE ON versi_berita_acara
    FOR EACH ROW EXECUTE FUNCTION tolak_perubahan();

CREATE TRIGGER riwayat_berita_acara_append_only
    BEFORE UPDATE OR DELETE ON riwayat_berita_acara
    FOR EACH ROW EXECUTE FUNCTION tolak_perubahan();
