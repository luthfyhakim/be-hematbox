# HematBox – Backend API

Backend API untuk aplikasi **HematBox**  
Dibangun dengan **Golang + Gin + GORM + MySQL + JWT**

---

## 🚀 Cara Menjalankan

1.  **Buat database MySQL**

    ```sql
    CREATE DATABASE hematbox;
    ```

2.  **Salin dan edit file .env.example menjadi .env**

    ```
    DB_HOST=127.0.0.1
    DB_PORT=3306
    DB_USER=root
    DB_PASS=
    DB_NAME=db_hematbox
    PORT=8080
    GIN_MODE=debug

    JWT_SECRET=rahasiawal
    JWT_REFRESH_SECRET=rahasiayangberbeda
    JWT_EXPIRE_MINUTES=60

    ```

3.  **Install dependency & jalankan server**

    ```
    go mod tidy
    air
    ```
    

    Server default: http://localhost:8080/api/v1



## 📂 Struktur Folder
```
be/
├── cmd/
│   └── main.go                 # Application entry point
├── config/
│   └── database.go             # Database configuration (GORM + MySQL)
├── internal/
│   ├── controller/             # HTTP handlers (Register, Login, Business CRUD)
│   ├── dto/                    # Data Transfer Objects (Request/Response structs)
│   ├── helper/                 # Utility functions (JWT, validation, etc.)
│   ├── middleware/             # Custom middleware (JWT auth, CORS, logging)
│   ├── model/                  # GORM models (User, Business, etc.)
│   ├── repository/             # Database layer (queries and operations)
│   ├── router/                 # HTTP routing setup
│   └── service/                # Business logic (hashing, JWT generation, etc.)
├── tmp/                        # Temporary files
├── uploads/                    # Uploaded files storage
├── air.toml                    # Hot reload configuration
├── .env                        # Environment variables (gitignored)
├── .env.example                # Environment variables template
├── go.mod                      # Go module dependencies
├── go.sum                      # Dependency checksums
└── README.md                   # Project documentation
```

## 🚀 Progress Fitur

| Status  | Fitur         | Deskripsi                                                                                    |
| ------- | ------------- | -------------------------------------------------------------------------------------------- |
| ✅ Done | **/register** | User baru bisa mendaftar sebagai `consumer` atau `business`.                                 |
| ✅ Done | **/login**    | Autentikasi user dengan email & password, menghasilkan **JWT** `access_token` selama 15 menit.        |
| ✅ Done | **/refresh**  | Merefresh token ketika akses token sudah habis nanti mengenerate `refresh token` selama 7 hari |
| ✅ Done | **/forgot-password** | Ketika user baik itu role `consumer` atau `business` dapat klik lupa password nanti ada token masuk ke email yang sudah terdaftar |
| ✅ Done | **/reset-password** | Setelah mendapatkan token user mengklik link yang ada di gmail lalu user merubah password yang terbaru |
| ✅ Done | **/profile**  | Mendapatkan data user by id                                                                  |
| ✅ Done | **/businesses**| Role `business` bisa menambahkan usaha mereka ke database lengkap fitur CRUD                  |
| ✅ Done | **/offers**    | Role `business` bisa menambahkan tawaran makanan mereka ke database lengka dengan harga, waktu awal, waktu akhir diambil lengkap dengan fitur CRUD |
| ✅ Done | **/reservation** | Role `user` bisa mereservasi makanan yang ditawarkan oleh role `business`. Selain itu juga bisa meilihat histori, filter status, update status role `business`, serta delete jika tidak jadi reservasi
