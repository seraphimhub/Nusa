# Riwayat Perubahan

Semua perubahan penting proyek Nusa dicatat di berkas ini.
Format mengikuti [Keep a Changelog](https://keepachangelog.com/id/1.1.0/) dan
[Semantic Versioning](https://semver.org/lang/id/). Setiap versi rilis ditandai
annotated tag `vX.Y.Z` serta GitHub Release. Prosedur rilis ada di
[docs/rilis.md](docs/rilis.md).

## [Belum dirilis]

### Ditambahkan

- `ExecuteContext` pada API Go dan runtime untuk membatalkan eksekusi lewat
  `context.Context`, misalnya dengan timeout.
- Batas ukuran `MaxStringLen`, `MaxListLen`, dan `MaxMapLen` pada `Limits`
  beserta nilai bawaannya.

### Diubah

- `dari_json` kini menjadi alias `urai_json` (teks JSON menjadi nilai Nusa).
  Sebelumnya `dari_json` terdaftar ke fungsi yang sama dengan `ke_json`
  (nilai Nusa menjadi teks JSON). Kode yang memakai `dari_json` untuk
  serialisasi harus beralih ke `ke_json`.
- Modul yang diimpor kini berbagi batas, anggaran langkah, kedalaman,
  konteks, stream masukan, dan prompt dengan runtime induk.

### Diperbaiki

- Daftar atau peta yang berisi dirinya sendiri tidak lagi membuat proses
  kehabisan tumpukan saat ditampilkan atau dibandingkan.
- Kedalaman sintaks dibatasi pada parser dan pemeriksa; indentasi pemformat
  juga dibatasi untuk blok yang sangat dalam.
- `SetGlobal` tidak lagi menimpa konstanta global.
- Nilai daftar dan peta yang disuntik lewat `SetGlobal` disalin secara
  mendalam sehingga mutasi pada satu runtime tidak terlihat di runtime lain.
- Operasi angka bulat (`+`, `-`, `*`, `/`, dan negasi) kini menghasilkan galat
  saat melewati jangkauan `int64`, bukan berputar diam-diam. `urai_json` juga
  menolak bilangan bulat JSON yang di luar jangkauan alih-alih membulatkannya.
- Komentar `EnableModules` kini menjelaskan bahwa cache modul hanya berlaku
  selama satu runtime.

## [1.3.0] - 2026-12-23

Rilis ini menguatkan Nusa sebagai bahasa yang bisa ditanam di aplikasi Go
dan dipakai untuk web: API embed publik, fungsi anonim, JSON, HTML escape,
serta akses berkas dan lingkungan.

### Ditambahkan

- Paket publik `github.com/seraphimhub/Nusa` dengan `Compile`, `CompileFile`,
  `NewRuntime`, `SetGlobal`, `Global`, `EnableModules`, `SetLimits`,
  `SetPromptWriter`, tipe `Error`, dan pembuat nilai `Text`, `Number`,
  `Decimal`, `Bool`, `List`, `Map`.
- Fungsi anonim `fungsi(x) { ... }` sebagai nilai: bisa disimpan di variabel,
  dikirim sebagai argumen, dan dikembalikan fungsi lain (closure).
- Fungsi teks `ganti`, `terdalam`, `potong_kiri`, dan `potong_kanan`.
- Fungsi JSON `ke_json` dan `urai_json`. `dari_json` tetap tersedia sebagai
  alias `ke_json`, kini mendukung daftar, teks, angka, logika, dan kosong.
- Fungsi `html_escape` untuk mengamankan teks pengguna pada markup HTML.
- Fungsi sistem `baca_env`, `waktu_sekarang`, dan `acak`.
- Opsi `--batas-langkah`/`--max-steps` dan `--batas-kedalaman`/`--max-depth`
  pada `nusa run`.
- Variabel global `argumen` berisi argumen baris perintah setelah nama berkas.
- Opsi `--global nama` (atau `-g`) pada `nusa cek` untuk variabel yang
  disuntik host, misalnya template web.
- Contoh `cmd/hostweb` beserta template `examples/web/halaman.nusa` dan
  `examples/web/api.nusa`.
- Contoh `examples/fungsi_anonim.nusa` dan `examples/argumen.nusa`.
- Uji render template host web dan uji fungsi baru.

### Diubah

- `SetPromptWriter` pada runtime kini benar-benar memisahkan prompt `> `
  dari keluaran program.
- Pemformat menulis fungsi anonim rapat: `fungsi(x)`.
- Nomor versi CLI dan referensi dokumentasi menjadi `1.3.0`.

### Diperbaiki

- Build paket publik gagal karena mengakses field runtime yang tidak
  tersedia dari luar paket.
- Contoh host web memakai `nusa.Environment` yang tidak ada; kini hanya
  memakai API publik.
- `tulis_file` tidak lagi diam saat penulisan berkas gagal.
- `ke_json` pada peta kini menghasilkan objek JSON sungguhan, bukan `{}`.
- Prompt input tidak lagi ikut tercetak pada keluaran yang dikirim ke
  pengguna saat `SetPromptWriter` dipakai.

## [1.2.0] - 2026-10-20

Rilis ini menambah tipe peta, sistem modul, pengetikan opsional, penanganan
galat, dan perkakas pengembangan (pemeriksa statis, pemformat, penjalur uji).

### Ditambahkan

- Tipe `peta` dengan literal `peta { "kunci": nilai }`, indeks, penugasan, dan
  iterasi satu variabel (kunci) maupun dua variabel (kunci dan nilai).
- Fungsi bawaan peta: `ada`, `kunci`, `nilai`, dan `ambil`. `panjang` kini
  menerima peta, dan `hapus` dapat menghapus kunci pada peta.
- Pernyataan `impor "modul.nusa"` untuk memuat modul dari berkas lain. Path
  diselesaikan relatif terhadap direktori berkas pemanggil, modul yang sama
  hanya dieksekusi satu kali, dan impor melingkar ditolak.
- Anotasi tipe opsional pada variabel (`buat x: angka = 1`), parameter
  (`fungsi f(x: angka)`), dan nilai kembalian (`fungsi f(x): angka`). Tipe
  yang dikenal: `angka`, `desimal`, `teks`, `logika`, `kosong`, `daftar`,
  `peta`, `fungsi`, dan `apa_saja`.
- Pernyataan `coba`/`tangkap` untuk menangani galat, beserta `lempar` untuk
  membuat galat sendiri. Nilai galat tertangkap dapat diindeks dengan kunci
  `pesan`, `baris`, dan `jejak`.
- Fungsi bawaan `pesan` dan `jejak` untuk membaca detail galat, serta
  `kudiag` untuk melihat status runtime.
- Blok `uji` berisi pemeriksaan `cek` untuk menulis pengujian di dalam berkas
  sumber, beserta perintah CLI `nusa uji` sebagai penjalur uji.
- Perintah CLI `nusa cek` sebagai pemeriksa statis: pemeriksaan tipe,
  variabel tak terdefinisi, dan variabel tak terpakai.
- Perintah CLI `nusa fmt` sebagai pemformat kode berbasis token yang menjaga
  komentar baris maupun blok.
- Paket `internal/tipe` sebagai satu sumber kebenaran nama tipe, dipakai
  parser, runtime, dan pemeriksa statis.
- Galat runtime kini menampilkan cuplikan sumber di sekitar baris penyebab
  beserta penanda kolom.
- Fuzz test untuk lexer, parser, dan runtime beserta seed awal.
- Opsi `nusa fmt -w` untuk menyimpan hasil ke berkas, `nusa fmt --cek` untuk
  sekadar memeriksa kerapian, dan dukungan direktori sebagai argumen.
- `nusa uji` tanpa argumen mencari berkas uji berufiks `_uji.nusa` dan
  `_test.nusa` pada direktori sekarang.
- Contoh baru: `peta.nusa`, `tipe.nusa`, `galat.nusa`, `galat_tipe.nusa`,
  `matematika_uji.nusa`, dan direktori `modul/`.
- Jumlah fungsi bawaan menjadi 30, dengan 127 test dan 246 kasus.

### Diubah

- CLI kini membuat runtime dengan pemuat modul sehingga `impor` bekerja pada
  `run` maupun REPL.
- Pesan galat leksikal dan parsing juga disertai cuplikan sumber.
- Nomor versi pada CLI menjadi `1.2.0`.

### Diperbaiki

- Galat indeks pada peta kini menunjuk kunci yang hilang dan menyarankan
  `ada` atau `ambil` sebagai alternatif.

## [1.1.0] - 2026-10-19

Rilis ini memperluas bahasa dengan daftar, loop rentang, penugasan gabungan,
serta pustaka fungsi bawaan.

### Ditambahkan

- Tipe `daftar` (`[1, 2, 3]`) dengan indeks, indeks negatif, dan penugasan
  elemen.
- Perulangan `untuk i dari a sampai b [langkah n]` dan `untuk x dalam daftar`.
- Operator penugasan gabungan `+=`, `-=`, `*=`, `/=`, `%=`.
- Pernyataan pencocokan nilai `pilih` dengan cabang `kasus` dan `bawaan`
  opsional; cabang pertama yang cocok dijalankan tanpa fallthrough.
- Pemanggilan fungsi langsung tanpa kata kunci `panggil`.
- Escape string `\n`, `\t`, `\r`, `\\`, `\"`, `\'`, `\0` dan literal kutip
  tunggal.
- Komentar blok `/* ... */`.
- 23 fungsi bawaan: teks (`panjang`, `potong`, `cari`, `pisah`, `gabung`,
  `huruf_besar`, `huruf_kecil`), konversi (`ke_teks`, `ke_angka`,
  `ke_desimal`, `tipe`), daftar (`tambahkan`, `hapus`, `urutkan`, `balik`,
  `jumlah`, `rentang`), dan matematika (`akar`, `pangkat`, `bulat`, `lantai`,
  `langit`, `mutlak`).
- Perintah CLI `nusa ast`, `nusa token`, serta dukungan `nusa berkas.nusa`.
- REPL mendukung input multi-baris dan menampilkan nilai ekspresi.
- Nomor kolom pada token dan pesan galat yang lebih jelas.
- Test lexer, parser, runtime, dan CLI.

### Diubah

- `dan`/`atau` kini memakai evaluasi short-circuit.
- Kesetaraan `==`/`!=` berlaku lintas tipe dan membandingkan daftar secara
  rekursif, bukan menghasilkan galat.
- `benar`/`salah` ditampilkan sebagai `benar`/`salah`, dan elemen teks di
  dalam daftar diberi tanda kutip.
- `kalau_tidak jika` resmi didukung pada rantai percabangan.
- Exit code `nusa run` bernilai 1 saat terjadi galat.

### Diperbaiki

- Parser salah memakai `)` milik pemanggilan dalam pada call bersarang seperti
  `jumlah(rentang(1, 101))`.
- Lexer panic saat berkas berakhir di tengah string yang belum ditutup.
- `kosong == kosong` dan perbandingan nilai bertipe berbeda tidak lagi
  menghasilkan galat.

### Dihapus

- Binary hasil build tidak lagi disertakan di repositori.

## [1.0.0] - 2026-07-01

Rilis stabil pertama: interpreter lengkap dengan sintaks Indonesia, memakai
nomor versi `1.0.0` pada CLI.

### Ditambahkan

- Lexer, parser Pratt, dan evaluator dasar.
- Variabel (`buat`), output (`tulis`), input (`membaca`).
- Percabangan `jika`/`kalau_tidak`.
- Perulangan `ulang` dan `selama` beserta `berhenti` dan `lanjutkan`.
- Fungsi `fungsi`/`kembali` dan pemanggilan `panggil`.
- Operator aritmatika, perbandingan, dan logika.
- CLI `run`, `repl`, `help`, dan `version`.

## Tonggak pra-1.0 (2026-04-14)

Versi awal dicatat sebagai tag ringan tanpa catatan rilis. Sejak 1.0.0 semua
rilis memakai annotated tag dan GitHub Release.

| Tag | Isi |
| --- | --- |
| [v0.3.0][v030] | Pernyataan `jika` dengan operator perbandingan |
| [v0.4.0][v040] | Perulangan `ulang` dan penanganan token `NEWLINE` |
| [v0.5.0][v050] | Fungsi dengan parameter dan pemanggilan `panggil` |
| [v0.6.0][v060] | Perbaikan duplikasi token operator plus |
| [v0.7.0][v070] | Operator aritmatika lengkap (`+`, `-`, `*`, `/`, `%`) |
| [v0.7.1][v071] | Operator perbandingan lengkap (`==`, `!=`, `>=`, `<=`) |
| [v0.7.2][v072] | Cabang `kalau_tidak` untuk pernyataan `jika` |

[1.3.0]: https://github.com/seraphimhub/Nusa/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/seraphimhub/Nusa/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/seraphimhub/Nusa/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/seraphimhub/Nusa/releases/tag/v1.0.0
[v030]: https://github.com/seraphimhub/Nusa/releases/tag/v0.3.0
[v040]: https://github.com/seraphimhub/Nusa/releases/tag/v0.4.0
[v050]: https://github.com/seraphimhub/Nusa/releases/tag/v0.5.0
[v060]: https://github.com/seraphimhub/Nusa/releases/tag/v0.6.0
[v070]: https://github.com/seraphimhub/Nusa/releases/tag/v0.7.0
[v071]: https://github.com/seraphimhub/Nusa/releases/tag/v0.7.1
[v072]: https://github.com/seraphimhub/Nusa/releases/tag/v0.7.2
