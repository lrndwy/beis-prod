CREATE TABLE public_service (
  id SERIAL PRIMARY KEY,
  title VARCHAR(255) NOT NULL,               -- nama layanan
  category VARCHAR(100) NOT NULL CHECK (category IN ('Warga Negara Indonesia', 'Warga Negara Asing')),
  sub_category VARCHAR(255),                 -- misalnya: 'Paspor Baru', 'Visa', dsb
  slug VARCHAR(255) UNIQUE,                  -- opsional: slug untuk URL
  is_published BOOLEAN DEFAULT TRUE,         -- untuk kontrol tampil/tidak
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE public_service_section (
  id SERIAL PRIMARY KEY,
  parent_id INT NOT NULL REFERENCES public_service(id) ON DELETE CASCADE,
  title VARCHAR(255) NOT NULL,             -- nama section (Umum, Persyaratan, Biaya, dst)
  description TEXT NOT NULL,               -- isi HTML string
  order_index INT DEFAULT 0,               -- urutan tampil
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);
