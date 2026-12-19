# Go-Lang Modules
[https://docs.google.com/presentation/d/1nzeNb7w_F4_yA-9C95EYCrggObhQWt9WronMuhIG5LE](https://docs.google.com/presentation/d/1nzeNb7w_F4_yA-9C95EYCrggObhQWt9WronMuhIG5LE)


# My Learning Curve
1. [https://github.com/RIOKOWI/pzn-belajar-golang-dasar](https://github.com/RIOKOWI/pzn-belajar-golang-dasar)
2. [https://github.com/RIOKOWI/pzn-belajar-golang-standard-library](https://github.com/RIOKOWI/pzn-belajar-golang-standard-library)
3. [https://github.com/RIOKOWI/pzn-belajar-golang-modules](https://github.com/RIOKOWI/pzn-belajar-golang-modules)
4. [https://github.com/RIOKOWI/pzn-belajar-golang-unit-test](https://github.com/RIOKOWI/pzn-belajar-golang-unit-test)
5. [https://github.com/RIOKOWI/pzn-belajar-golang-goroutines](https://github.com/RIOKOWI/pzn-belajar-golang-goroutines)
6. [https://github.com/RIOKOWI/pzn-belajar-golang-context](https://github.com/RIOKOWI/pzn-belajar-golang-context)
7. [https://github.com/RIOKOWI/pzn-belajar-golang-database-mysql](https://github.com/RIOKOWI/pzn-belajar-golang-database-mysql)
8. [https://github.com/RIOKOWI/pzn-belajar-golang-embed](https://github.com/RIOKOWI/pzn-belajar-golang-embed)
9. [https://github.com/RIOKOWI/pzn-belajar-golang-web](https://github.com/RIOKOWI/pzn-belajar-golang-web)
10. [https://github.com/RIOKOWI/pzn-belajar-golang-http-router](https://github.com/RIOKOWI/pzn-belajar-golang-http-router)
11. [https://github.com/RIOKOWI/pzn-belajar-golang-json](https://github.com/RIOKOWI/pzn-belajar-golang-json)
12. [https://github.com/RIOKOWI/pzn-belajar-golang-restful-api](https://github.com/RIOKOWI/pzn-belajar-golang-restful-api)
13. [https://github.com/RIOKOWI/pzn-belajar-golang-dependency-injection](https://github.com/RIOKOWI/pzn-belajar-golang-dependency-injection)
14. [https://github.com/RIOKOWI/pzn-belajar-golang-logging](https://github.com/RIOKOWI/pzn-belajar-golang-logging)
15. [https://github.com/RIOKOWI/pzn-belajar-golang-generics](https://github.com/RIOKOWI/pzn-belajar-golang-generics)
16. [https://github.com/RIOKOWI/pzn-belajar-golang-database-migration](https://github.com/RIOKOWI/pzn-belajar-golang-database-migration)
17. [https://github.com/RIOKOWI/pzn-belajar-golang-validation](https://github.com/RIOKOWI/pzn-belajar-golang-validation)
18. [https://github.com/RIOKOWI/pzn-belajar-golang-viper](https://github.com/RIOKOWI/pzn-belajar-golang-viper)
19. [https://github.com/RIOKOWI/pzn-belajar-golang-fiber](https://github.com/RIOKOWI/pzn-belajar-golang-fiber)
20. [https://github.com/RIOKOWI/pzn-belajar-golang-gorm](https://github.com/RIOKOWI/pzn-belajar-golang-gorm)
21. [https://github.com/RIOKOWI/pzn-belajar-golang-redis](https://github.com/RIOKOWI/pzn-belajar-golang-redis)


---


# Pengenalan

## Sebelum Ada Go Modules
- Saat kita membuat aplikasi, biasanya kita akan menggunakan library atau dependency dari project lain.
- Sebelum ada Go Modules, management untuk dependency sangat sulit dilakukan di Go-Lang.
- Biasanya kita akan meng-copy semua source code library atau dependency lain ke project kita, hal ini membuat project kita menjadi bengkak karena penuh dengan library orang lain.
- Atau biasanya library orang lain akan kita save di GOPATH directory, namun hal ini akan sulit jika ternyata beberapa aplikasi butuh library yang sama dengan versi yang berbeda


## Go-Modules
- Go-Modules mulai dikenalkan di Go-lang 1.11 and 1.12
- Dengan Go-Modules, kita bisa membuat project dengan mudah dan dependency management yang sangat mudah


---

# Membuat Module
## Membuat Module
- Untuk membuat module baru, kita bisa menggunakan perintah : 
```bash
go mod init nama-module
```
- Go-Lang akan secara otomatis membuat file go.mod yang berisikan informasi nama module dan juga versi Go-Lang yang kita gunakan


## Rilis Module
- Go-Lang terintegrasi baik dengan Git
- Untuk merilis module, kita hanya perlu membuat Tag di Git


contoh di :
- [https://github.com/RIOKOWI/go-say-hello](https://github.com/RIOKOWI/go-say-hello)

---

# Menambah Dependency
## Menambah Dependency

```bash
go get nama-module
go get github.com/RIOKOWI/go-say-hello      
```

contoh di file :
- [go.mod](go.mod)
- [go.sum](go.sum)
- [main.go](main.go)

---

# Upgrade Module
## Upgrade Module

- Untuk melakukan upgrade module, kita hanya cukup membuat tag baru di Git


contoh di :
- [https://github.com/RIOKOWI/go-say-hello](https://github.com/RIOKOWI/go-say-hello)

---

# Upgrade Dependency
## Upgrade Dependency

- Untuk upgrade dependency ke versi terbaru, kita bisa mengubah isi go.mod, lalu mengubah tag nya menjadi tag terbaru
- Untuk mendownload versi terbaru, gunakan perintah : 
```
go get
```

contoh di file :
- [go.mod](go.mod)
- [go.sum](go.sum)

---

# Major Upgrade
## Major Upgrade

- Major upgrade biasanya terjadi dikarenakan ada perubahan pada isi kode program kita, sehingga membuatnya tidak backward compatible
- Sebaiknya hal ini sebisa mungkin dihindari
- Namun jika tidak bisa dihindari, strategy terbaik adalah merubah nama module
```bash
PS C:\Users\owi\pzn-belajar-golang-modules> go get github.com/RIOKOWI/go-say-hello/v2
go: downloading github.com/RIOKOWI/go-say-hello/v2 v2.0.0
go: added github.com/RIOKOWI/go-say-hello/v2 v2.0.0
```

contoh di file :
- [https://github.com/RIOKOWI/go-say-hello](https://github.com/RIOKOWI/go-say-hello)
- [go.mod](go.mod)
- [go.sum](go.sum)
- [main.go](main.go)

---