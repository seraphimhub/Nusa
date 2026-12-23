# Kesiapan Bahasa Nusa untuk Pengembangan Web

Dokumen ini merangkum hasil audit kemampuan bahasa Nusa untuk dipakai
menulis aplikasi web. Semua poin di bawah diverifikasi dengan menjalankan
program `.nusa` sungguhan, bukan dengan membaca kode saja.

Ringkas: **Nusa sudah cukup untuk menulis aplikasi web bersama host Go,
tetapi belum bisa menjalankan server sendiri.** Operasi berkas, JSON,
escaping HTML, fungsi anonim, dan akses properti sudah tersedia; yang belum
ada adalah jaringan, FFI dua arah, dan konkurensi.

## Yang Sudah Bisa Digunakan

| Kebutuhan web | Status | Bukti |
| --- | --- | --- |
| Render HTML | Siap | `gabung(daftar, "")` setelah loop menghasilkan markup utuh |
| Escape HTML | Siap | `html_escape(teks)` untuk nilai dari pengguna |
| Serialisasi JSON | Siap | `ke_json(peta)` dan `urai_json(teks)` |
| Handler sebagai nilai | Siap | Fungsi anonim `fungsi(req) { ... }` dan higher-order |
| Penanganan error per-request | Siap | `coba`/`tangkap` mengembalikan peta `pesan` |
| Partial/template terpisah | Siap | `impor "bagian.nusa"`, modul di-cache sekali jalan |
| Embed dari Go | Siap | `nusa.CompileFile` + `nusa.NewRuntime` + `SetGlobal` |
| Operasi berkas | Siap | `baca_file`, `tulis_file` |
| Konfigurasi | Siap | `baca_env`, `argumen`, `--batas-langkah`, `--batas-kedalaman` |
| Performa render | Memadai | 20.000 iterasi loop selesai dalam 0,075 detik |

Contoh render HTML yang berhasil:

```nusa
buat baris = []
untuk i dari 1 sampai 3 {
    tambahkan(baris, "<li>Item " + i + "</li>")
}
tulis gabung(baris, "")
```

## Yang Belum Ada (Blocker)

1. **Jaringan.** Tidak ada `server`, `dengar`, atau klien HTTP. Tidak ada
   cara membuka socket, menentukan port, atau menerima request.
2. **FFI / embedding dua arah.** Go bisa menjalankan Nusa, tetapi Nusa tidak
   bisa memanggil Go. Tanpa ini, Nusa tidak bisa menjalankan server HTTP
   sendiri; hanya bisa jadi template yang dijalankan oleh host Go.
3. **Literal dict.** `{ "a": 1 }` gagal di-parse. Peta harus ditulis
   `peta { "a": 1 }`.
4. **Pemisah statement `;`.** Setiap statement harus dipisah baris baru.
5. **Concurrency.** Tidak ada thread, channel, atau select. Program
   sekuensial.

Beberapa blocker lama sudah ditutup: operasi berkas, literal fungsi anonim,
akses properti `obj.nama`, fungsi teks (`ganti`, `terdalam`, `potong_kiri`,
`potong_kanan`), JSON, escaping HTML, dan opsi batas eksekusi pada CLI.

## Jalur yang Direkomendasikan

### Tahap 1 — Nusa sebagai bahasa render (mulai sekarang, tanpa tunggu)

Pola: Go melayani HTTP, Nusa menulis logika dan markup.

- Go memakai `net/http` sebagai host.
- Halaman dan partial ditulis sebagai berkas `.nusa`.
- Go mem-parse sekali lalu mengeksekusi ulang AST per request dengan
  environment baru, sehingga variabel per-request tidak bocor.
- Data dari request (query string, form) diteruskan lewat environment.

Kelebihan: seluruh logika aplikasi tetap dalam Nusa, dan bottleneck
jaringan ditangani Go yang memang sudah matang untuk itu.

Kekurangan: validasi input dan routing tetap di Go, sehingga logika
terbelah dua bahasa.

Contoh siap pakai: `cmd/hostweb` dengan template `examples/web`. Jalankan
`go run ./cmd/hostweb` lalu buka <http://localhost:8080/>.

### Tahap 2 — Tutup gap bahasa yang murah (sebagian besar sudah selesai)

Sudah tersedia: `baca_file`, `tulis_file`, `baca_env`, `waktu_sekarang`,
`acak`, opsi CLI `--batas-langkah`/`--batas-kedalaman`, fungsi teks `ganti`,
`terdalam`, `potong_kiri`, `potong_kanan`, serta literal fungsi anonim dan
akses properti `obj.nama`.

### Tahap 3 — Server bawaan (besar, tapi membuka jalan mandiri)

- Fungsi berkonteks: `dengar(port, handler)` yang menjalankan server HTTP
  dengan router sederhana berbasis peta rute.
- Objek `Request` dan `Response` dengan akses properti.
- Fungsi `ke_json` dan `dari_json`.

Pada tahap ini Nusa bisa menjalankan web server sendiri:

```nusa
rute = peta {}
rute["/"] = fungsi(req) {
    kembali "<h1>Halo " + req.kueri["nama"] + "!</h1>"
}

dengar(8080, rute)
```

## Urutan Kerja yang Disarankan

1. Bangun satu contoh web nyata dengan pola Tahap 1 memakai Go host, lalu
   ukur bagian mana yang terasa ganjil. Pengalaman nyata lebih informatif
   daripada perkiraan.
2. Tutup gap Tahap 2 yang memang terasa saat menulis web.
3. Pertimbangkan Tahap 3 setelah server bawaan benar-benar ada.
