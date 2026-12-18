# poc-reset-config

PoC untuk membuktikan Viper dapat memantau perubahan file konfigurasi dan memberi tahu aplikasi agar menerapkan konfigurasi baru tanpa restart. Contoh ini memakai Go dan Viper; `LogConnector` mensimulasikan reconnect database tanpa membutuhkan server database.

## Jalankan

```sh
go mod tidy
go run .
```

Opsional, berikan path config sebagai argumen:

```sh
go run . ./config.yaml
```

Ubah `database.host`, `database.port`, atau field database lain di `config.yaml`. Log `database reconnect requested` akan muncul setelah perubahan diterima. Aplikasi tetap berjalan sampai menerima Ctrl+C.

Endpoint `GET http://localhost:8080/config` menampilkan konfigurasi aktif dalam JSON. Endpoint membaca konfigurasi terbaru pada setiap request, jadi perubahan yang berhasil diterapkan akan terlihat pada request berikutnya. Password database sengaja tidak disertakan dalam respons.

## Alur

1. `main.go` di root project menghubungkan watcher, connector, HTTP endpoint, dan graceful shutdown.
2. `config` membaca dan memvalidasi config awal.
3. Viper `WatchConfig` dan `OnConfigChange` mendeteksi event file.
4. Config baru di-decode dan divalidasi. Config tidak valid ditolak, konfigurasi aktif dipertahankan.
5. Callback `ApplyFunc` dipanggil hanya ketika nilai berubah. Callback sukses menjadikan config baru sebagai config aktif.
6. `internal/database.LogConnector` memperlihatkan titik integrasi reconnect. Implementasi sungguhan sebaiknya membuat pool baru dan memverifikasinya sebelum menukar pool aktif dan menutup pool lama.
7. `internal/handler` menangani endpoint HTTP dan membaca konfigurasi aktif untuk setiap request.

Callback berjalan pada goroutine watcher Viper dan diserialisasi oleh mutex. Jangan menahan callback terlalu lama. Untuk produksi, tambahkan timeout, shutdown/close untuk watcher dan pool, retry/backoff, serta strategi swap pool yang atomik.

## Batas PoC

PoC ini hanya membuktikan reload file dan notifikasi ke lapisan aplikasi. Ia tidak membuka koneksi database sungguhan. `config.yaml` berisi kredensial contoh; jangan taruh secret produksi di file yang dikomit.
