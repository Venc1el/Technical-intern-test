# Stability Team Technical Test

This repository contains a simple Task Manager API built with Go and Fiber.
Your task is to improve the stability and correctness of this system.

## Setup

Install dependencies:
go mod tidy

Run the server:
go run main.go

Server will run at:
http://localhost:3000

## Available Endpoints

GET /tasks  
GET /tasks/:id  
POST /tasks  
DELETE /tasks/:id

## Your Tasks

1. Run the project
2. Identify issues or bugs
3. Fix the issues
4. Add one improvement to the project

Examples of improvements:
- input validation
- better error handling
- improved API responses
- code refactoring

## Submission

Submit a GitHub repository containing:
- your updated code
- a README explaining:
  - what issues you found
  - how you fixed them
  - what improvement you added

# RESULT

## Masalah yang Ditemukan

1. Status code di `GetTask` awalnya `200` yang harusnya untuk ketika output berhasil, seharusnya `404` agar sesuai ketika task tidak ditemukan.

2. Di `CreateTask` tidak ada return status code yang sesuai standar untuk ketika data berhasil dibuat, seharusnya `201`.

3. Di `DeleteTask` tidak ada pengecekan apakah id yang ingin dihapus ada atau tidak, sehingga selalu mengembalikan pesan "deleted" meskipun id tidak ditemukan.

---

## Perbaikan yang Dilakukan

1. Mengganti status code di `GetTask` dari `200` menjadi `404` agar sesuai output ketika task tidak ditemukan.

2. Menambahkan return status `201` di `CreateTask` sesuai standar untuk created.

3. Menambahkan variabel baru untuk pengecekan apakah id ada atau tidak di `DeleteTask`, jika tidak ada maka mengembalikan status `404`.

---

## Improvement yang Dilakukan

1. Menambahkan validasi input dari user di `CreateTask` jika title kosong, harusnya tidak bisa ditambahkan dan akan mengembalikan status `400` dengan pesan error.
2. Menambahkan library AIR agar auto refresh server ketika ada perubahan di code.
