DROP TABLE IF EXISTS provinsi, kota, kecamatan, desa;

CREATE TABLE provinsi (
    id BIGSERIAL PRIMARY KEY,
    code INT NOT NULL,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_provinsi_code UNIQUE (code),
    CONSTRAINT uq_provinsi_name UNIQUE (name)
);

CREATE TABLE kota (
    id BIGSERIAL PRIMARY KEY,
    code INT NOT NULL,
    name VARCHAR(255) NOT NULL,
    provinsi_code INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (provinsi_code) REFERENCES provinsi (code),
    CONSTRAINT uq_kota_code UNIQUE (code),
    CONSTRAINT uq_kota_name UNIQUE (name)
);

CREATE INDEX idx_kota_provinsi_code ON kota (provinsi_code);

CREATE TABLE kecamatan (
    id BIGSERIAL PRIMARY KEY,
    code INT NOT NULL,
    name VARCHAR(255) NOT NULL,
    kota_code INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (kota_code) REFERENCES kota (code),
    CONSTRAINT uq_kecamatan_code UNIQUE (code),
    CONSTRAINT uq_kecamatan_name UNIQUE (name)
);

CREATE INDEX idx_kecamatan_kota_code ON kecamatan (kota_code);

CREATE TABLE desa (
    id BIGSERIAL PRIMARY KEY,
    code INT NOT NULL,
    name VARCHAR(255) NOT NULL,
    kodepos INT NOT NULL,
    kecamatan_code INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (kecamatan_code) REFERENCES kecamatan (code),
    CONSTRAINT uq_desa_code UNIQUE (code),
    CONSTRAINT uq_desa_name UNIQUE (name)
);

CREATE INDEX idx_desa_kecamatan_code ON desa (kecamatan_code);