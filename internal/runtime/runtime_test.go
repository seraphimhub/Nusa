package runtime_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/seraphimhub/Nusa/internal/lexer"
	"github.com/seraphimhub/Nusa/internal/parser"
	"github.com/seraphimhub/Nusa/internal/runtime"
)

func execute(t *testing.T, source string) (string, runtime.Object) {
	t.Helper()
	return executeWithInput(t, source, "")
}

func executeWithInput(t *testing.T, source string, input string) (string, runtime.Object) {
	t.Helper()

	tokens := lexer.Tokenize(source)
	p := parser.New(tokens)
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("galat parser: %v\nsource:\n%s", p.Errors(), source)
	}

	var out bytes.Buffer
	rt := runtime.NewWithIO(&out, strings.NewReader(input))
	result := rt.Execute(program)
	return out.String(), result
}

func executeWithLimits(t *testing.T, source string, limits runtime.Limits) (string, runtime.Object) {
	t.Helper()

	tokens := lexer.Tokenize(source)
	p := parser.New(tokens)
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("galat parser: %v\nsource:\n%s", p.Errors(), source)
	}

	var out bytes.Buffer
	rt := runtime.NewWithIO(&out, strings.NewReader(""))
	rt.SetLimits(limits)
	result := rt.Execute(program)
	return out.String(), result
}

func TestKedalamanInspectDibatasi(t *testing.T) {
	keluar, result := execute(t, `
buat x = 1
ulang 2000 { x = [x] }
tulis x
`)
	if result != nil {
		t.Fatalf("eksekusi gagal: %v", result)
	}
	if !strings.Contains(keluar, "...") {
		t.Errorf("keluaran tidak memuat penanda batas kedalaman")
	}
}

func TestOverflowAngkaBulat(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{"tambah", "tulis 9223372036854775807 + 1"},
		{"kurang", "buat m = -9223372036854775807 - 1\ntulis m - 1"},
		{"kali", "tulis 9223372036854775807 * 2"},
		{"negasi", "buat m = -9223372036854775807 - 1\ntulis -m"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, result := execute(t, test.source)
			errObj, ok := result.(*runtime.Error)
			if !ok {
				t.Fatalf("ingin galat overflow, dapat %T: %v", result, result)
			}
			if !strings.Contains(errObj.Message, "melebihi jangkauan") {
				t.Errorf("pesan = %q, ingin menyebut jangkauan angka", errObj.Message)
			}
		})
	}
}

func TestJSONAngkaBesar(t *testing.T) {
	expectOutput(t, `
tulis urai_json("9223372036854775807") == 9223372036854775807
`, "benar")

	_, result := execute(t, `tulis urai_json("9223372036854775808")`)
	errObj, ok := result.(*runtime.Error)
	if !ok {
		t.Fatalf("ingin galat angka besar, dapat %T: %v", result, result)
	}
	if !strings.Contains(errObj.Message, "di luar jangkauan") {
		t.Errorf("pesan = %q", errObj.Message)
	}
}

func TestCobaTangkap(t *testing.T) {
	expectOutput(t, `
fungsi bagi(a, b) {
    jika b == 0 {
        lemparkan "pembagian dengan nol"
    }
    kembali a / b
}

coba {
    tulis bagi(10, 0)
} tangkap g {
    tulis "tertangkap: " + g["pesan"]
    tulis "baris: " + g["baris"]
    tulis "tipe: " + tipe(g)
    tulis "jejak: " + g["jejak"]
}

tulis bagi(10, 2)
`, "tertangkap: pembagian dengan nol\nbaris: 4\ntipe: galat\njejak: [\"bagi (baris 10)\"]\n5")
}

func TestCobaTanpaGalatDanTanpaNama(t *testing.T) {
	expectOutput(t, `
coba {
    tulis "aman"
} tangkap {
    tulis "tidak akan tercetak"
}

coba {
    buat x = 1 / 0
} tangkap {
    tulis "tertangkap tanpa nama"
}
`, "aman\ntertangkap tanpa nama")
}

func TestLemparkanNilai(t *testing.T) {
	expectOutput(t, `
coba {
    lemparkan 42
} tangkap g {
    tulis "pesan: " + pesan(g)
}

coba {
    lemparkan "teks galat"
} tangkap g {
    tulis pesan(g)
}
`, "pesan: 42\nteks galat")
}

func TestLemparkanUlang(t *testing.T) {
	expectOutput(t, `
coba {
    coba {
        lemparkan "dari dalam"
    } tangkap g {
        lemparkan g
    }
} tangkap h {
    tulis "luar: " + pesan(h)
}
`, "luar: dari dalam")
}

func TestCobaMeneruskanKendaliPerulangan(t *testing.T) {
	expectOutput(t, `
buat hasil = ""
untuk i dari 1 sampai 4 {
    coba {
        jika i == 2 {
            lanjutkan
        }
        jika i == 4 {
            berhenti
        }
        hasil += ke_teks(i)
    } tangkap g {
        hasil += "x"
    }
}
tulis hasil
`, "13")
}

func TestGalatTidakTertangkapTetapMenghentikanProgram(t *testing.T) {
	_, result := execute(t, `
fungsi gagal() {
    lemparkan "berhenti di sini"
}

coba {
    gagal()
} tangkap g {
    tulis "tertangkap"
}

buat x = 1 / 0
`)
	if result == nil || result.Type() != runtime.ERROR_OBJ {
		t.Fatalf("ingin galat runtime, dapat %#v", result)
	}
	if !strings.Contains(result.Inspect(), "pembagian dengan nol") {
		t.Errorf("galat = %q", result.Inspect())
	}
}

func TestGalatBuiltinTertangkap(t *testing.T) {
	expectOutput(t, `
coba {
    tulis panjang(123)
} tangkap g {
    tulis "pesan: " + pesan(g)
    tulis "jejak kosong: " + panjang(jejak(g))
}
`, "pesan: panjang() hanya menerima teks, daftar, atau peta; mendapat angka\njejak kosong: 0")
}

func TestGalatPesanDanJejakSalahTipe(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{"pesan bukan galat", `tulis pesan(1)`, "membutuhkan objek galat"},
		{"kunci galat tidak dikenal", "coba { lemparkan \"x\" } tangkap g { tulis g[\"salah\"] }", "kunci galat"},
		{"indeks galat bukan teks", "coba { lemparkan \"x\" } tangkap g { tulis g[0] }", "hanya bisa diindeks dengan teks"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, result := execute(t, test.source)
			if result == nil || result.Type() != runtime.ERROR_OBJ {
				t.Fatalf("ingin galat runtime, dapat %#v", result)
			}
			if !strings.Contains(result.Inspect(), test.want) {
				t.Errorf("galat = %q, ingin mengandung %q", result.Inspect(), test.want)
			}
		})
	}
}

func TestPetaDasar(t *testing.T) {
	expectOutput(t, `
buat data = peta { "nama": "Budi", "umur": 17 }
tulis data["nama"]
tulis panjang(data)
tulis ada(data, "umur")
tulis ada(data, "nilai")
tulis ambil(data, "nilai", "tidak ada")

data["umur"] += 1
tulis data["umur"]
data["kelas"] = "XI"
tulis kunci(data)
tulis nilai(data)

hapus(data, "kelas")
tulis data
tulis data == peta { "nama": "Budi", "umur": 18 }
`, `Budi
2
benar
salah
tidak ada
18
["nama", "umur", "kelas"]
["Budi", 18, "XI"]
peta{"nama": "Budi", "umur": 18}
benar`)
}

func TestPetaIterasiDanKosong(t *testing.T) {
	expectOutput(t, `
buat data = peta { "a": 1, "b": 2 }

untuk k, v dalam data {
    tulis k + "=" + v
}

untuk k dalam data {
    tulis k
}

buat petaKosong = peta {}
tulis petaKosong
tulis panjang(petaKosong)
`, "a=1\nb=2\na\nb\npeta{}\n0")
}

func TestUntukDuaVariabelDaftarDanTeks(t *testing.T) {
	expectOutput(t, `
untuk i, v dalam [10, 20] {
    tulis ke_teks(i) + ":" + v
}

untuk i, c dalam "ab" {
    tulis ke_teks(i) + c
}
`, "0:10\n1:20\n0a\n1b")
}

func TestPetaGalat(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{"kunci tidak ada", `buat d = peta { "a": 1 }
tulis d["b"]`, "tidak ada di peta"},
		{"kunci tidak valid", `buat d = peta {}
d[[1, 2]] = 1`, "kunci peta harus"},
		{"hapus kunci hilang", `buat d = peta { "a": 1 }
hapus(d, "b")`, "tidak ada di peta"},
		{"iterasi bukan koleksi", `untuk x dalam 12 { tulis x }`, "hanya bisa mengulang"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, result := execute(t, test.source)
			if result == nil || result.Type() != runtime.ERROR_OBJ {
				t.Fatalf("ingin galat runtime, dapat %#v", result)
			}
			if !strings.Contains(result.Inspect(), test.want) {
				t.Errorf("galat = %q, ingin mengandung %q", result.Inspect(), test.want)
			}
		})
	}
}

func TestKonstantaTetap(t *testing.T) {
	expectOutput(t, `
tetap PI = 3.14
buat jariJari = 2
tulis PI * jariJari
`, "6.28")
}

func TestKonstantaTidakBisaDiubah(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{"penugasan biasa", "tetap PI = 3\nPI = 4\ntulis PI\n"},
		{"penugasan gabungan", "tetap PI = 3\nPI += 1\n"},
		{"deklarasi ulang", "tetap PI = 3\nbuat PI = 4\n"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, result := execute(t, test.source)
			if result == nil || result.Type() != runtime.ERROR_OBJ {
				t.Fatalf("ingin galat runtime, dapat %#v", result)
			}
			if !strings.Contains(result.Inspect(), "konstanta") {
				t.Errorf("galat = %q, ingin menyebut konstanta", result.Inspect())
			}
		})
	}
}

func TestKonstantaBolehDibayangiDiScopeLokal(t *testing.T) {
	expectOutput(t, `
tetap PI = 3

fungsi hitung() {
    buat PI = 4
    kembali PI
}

tulis hitung()
tulis PI
`, "4\n3")
}

func TestBatasKedalamanRekursi(t *testing.T) {
	_, result := executeWithLimits(t, `
fungsi turun(n) {
    kembali turun(n + 1)
}
tulis turun(0)
`, runtime.Limits{MaxDepth: 50, MaxSteps: 100000})

	if result == nil || result.Type() != runtime.ERROR_OBJ {
		t.Fatalf("ingin galat runtime, dapat %#v", result)
	}
	msg := result.Inspect()
	if !strings.Contains(msg, "kedalaman pemanggilan melebihi batas 50") {
		t.Errorf("pesan = %q", msg)
	}
	if !strings.Contains(msg, "di turun (dipanggil pada baris 3)") {
		t.Errorf("jejak pemanggilan hilang: %q", msg)
	}
	if n := strings.Count(msg, "di turun"); n > 10 {
		t.Errorf("jejak tidak dipotong: %d frame", n)
	}
}

func TestBatasLangkahEksekusi(t *testing.T) {
	_, result := executeWithLimits(t, `
buat i = 0
selama benar {
    i += 1
}
`, runtime.Limits{MaxDepth: 100, MaxSteps: 5000})

	if result == nil || result.Type() != runtime.ERROR_OBJ {
		t.Fatalf("ingin galat runtime, dapat %#v", result)
	}
	if !strings.Contains(result.Inspect(), "batas eksekusi terlampaui") {
		t.Errorf("pesan = %q", result.Inspect())
	}
}

func TestJejakPemanggilanBerlapis(t *testing.T) {
	_, result := executeWithLimits(t, `
fungsi bagi() {
    kembali 1 / 0
}
fungsi panggilBagi() {
    kembali bagi()
}
tulis panggilBagi()
`, runtime.DefaultLimits())

	if result == nil || result.Type() != runtime.ERROR_OBJ {
		t.Fatalf("ingin galat runtime, dapat %#v", result)
	}
	msg := result.Inspect()
	for _, want := range []string{
		"pembagian dengan nol",
		"di bagi (dipanggil pada baris 6)",
		"di panggilBagi (dipanggil pada baris 8)",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("jejak %q tidak ditemukan pada:\n%s", want, msg)
		}
	}
}

func mustRun(t *testing.T, source string) string {
	t.Helper()
	out, result := execute(t, source)
	if result != nil && result.Type() == runtime.ERROR_OBJ {
		t.Fatalf("galat runtime: %s", result.Inspect())
	}
	return strings.TrimRight(out, "\n")
}

func expectOutput(t *testing.T, source string, want string) {
	t.Helper()
	got := mustRun(t, source)
	if got != want {
		t.Errorf("output salah.\ningin:\n%s\ndapat:\n%s", want, got)
	}
}

func TestArithmeticAndOutput(t *testing.T) {
	expectOutput(t, `
tulis 1 + 2 * 3
tulis 10 / 3
tulis 10 % 3
tulis "umur " + 25
tulis 2.5 + 1
`, "7\n3\n1\numur 25\n3.5")
}

func TestIfAndLoops(t *testing.T) {
	expectOutput(t, `
buat total = 0
untuk i dari 1 sampai 5 {
    jika i == 3 {
        lanjutkan
    }
    total += i
}
tulis total

ulang 3 {
    total += 1
}
tulis total

buat n = 0
selama n < 2 {
    n += 1
}
tulis n
`, "12\n15\n2")
}

func TestBreakInFor(t *testing.T) {
	expectOutput(t, `
untuk i dari 1 sampai 100 {
    jika i == 4 {
        berhenti
    }
    tulis i
}
`, "1\n2\n3")
}

func TestForInAndLists(t *testing.T) {
	expectOutput(t, `
buat buah = ["apel", "jeruk"]
buah[0] = "mangga"
tulis buah
tulis buah[-1]
untuk x dalam buah {
    tulis x
}
untuk aksara dalam "ab" {
    tulis aksara
}
tulis panjang(buah)
`, `["mangga", "jeruk"]
jeruk
mangga
jeruk
a
b
2`)
}

func TestBreakContinueInForIn(t *testing.T) {
	expectOutput(t, `
buat hasil = ""
untuk x dalam [1, 2, 3, 4] {
    jika x == 2 {
        lanjutkan
    }
    jika x == 4 {
        berhenti
    }
    hasil += ke_teks(x)
}
tulis hasil
`, "13")
}

func TestFunctionsRecursionAndScope(t *testing.T) {
	expectOutput(t, `
fungsi faktorial(n) {
    jika n <= 1 {
        kembali 1
    }
    kembali n * faktorial(n - 1)
}
tulis faktorial(5)

fungsi ubah() {
    x = 10
}
buat x = 1
ubah()
tulis x
`, "120\n10")
}

func TestReturnFromLoop(t *testing.T) {
	expectOutput(t, `
fungsi cariPertama(daftar, target) {
    untuk x dalam daftar {
        jika x == target {
            kembali benar
        }
    }
    kembali salah
}
tulis cariPertama([1, 2, 3], 2)
tulis cariPertama([1], 5)
`, "benar\nsalah")
}

func TestStringAndNegativeIndex(t *testing.T) {
	expectOutput(t, `
tulis "nusa"[0]
tulis "nusa"[-1]
tulis potong("Halo Dunia", 5)
`, "n\na\nDunia")
}

func TestShortCircuitEvaluation(t *testing.T) {
	expectOutput(t, `
buat aman = salah dan (1 / 0 == 0)
tulis aman
tulis benar atau (1 / 0 == 0)
`, "salah\nbenar")
}

func TestStrukturMelingkar(t *testing.T) {
	expectOutput(t, `
buat a = [1]
tambahkan(a, a)
tulis a
tulis a == a

buat b = [1]
tambahkan(b, b)
tulis a == b

buat c = [1, 2]
tulis a == c

buat p = peta {"x": 1}
p["diri"] = p
tulis p
tulis p == p
`, `[1, [...]]
benar
benar
salah
peta{"x": 1, "diri": peta{...}}
benar`)
}

func TestEqualityAcrossTypes(t *testing.T) {
	expectOutput(t, `
tulis 1 == 1
tulis 1 == "1"
tulis kosong == kosong
tulis [1, 2] == [1, 2]
tulis [1] != [2]
tulis 1 == 1.0
`, "benar\nsalah\nbenar\nbenar\nbenar\nbenar")
}

func TestBuiltins(t *testing.T) {
	expectOutput(t, `
tulis huruf_besar("nusa")
tulis huruf_kecil("NUSA")
tulis cari("Halo Dunia", "Dunia")
tulis gabung(["a", "b"], "-")
tulis jumlah([1, 2, 3])
tulis jumlah([1, 2.5])
tulis tipe(1) + " " + tipe(1.5) + " " + tipe("a") + " " + tipe(benar) + " " + tipe(kosong) + " " + tipe([])
tulis urutkan([3, 1, 2])
tulis balik([1, 2, 3])
tulis rentang(1, 5, 2)
tulis ke_angka("42") + 1
tulis ke_teks(benar)
tulis ke_desimal("2.5") + 1
tulis mutlak(-3)
tulis bulat(2.6) + " " + lantai(2.6) + " " + langit(2.1)
tulis pangkat(2, 8)
tulis akar(9)
`, `NUSA
nusa
5
a-b
6
3.5
angka desimal teks logika kosong daftar
[1, 2, 3]
[3, 2, 1]
[1, 3]
43
benar
3.5
3
3 2 3
256
3`)
}

func TestFunctionLiteral(t *testing.T) {
	expectOutput(t, `
buat tambah = fungsi(a, b) { kembali a + b }
tulis tambah(2, 3)

buat buatPenambah = fungsi(n) {
    kembali fungsi(x) { kembali x + n }
}
buat tambahLima = buatPenambah(5)
tulis tambahLima(10)

buat terapkan = fungsi(f, nilai) { kembali f(nilai) }
tulis terapkan(fungsi(x) { kembali x * x }, 6)
`, `5
15
36`)
}

func TestJSONAndHTML(t *testing.T) {
	expectOutput(t, `
buat data = urai_json("{\"nama\":\"Budi\",\"umur\":17,\"skor\":2.5,\"aktif\":true,\"nilai\":[1,2,3],\"kosong\":null}")
tulis data["nama"] + " " + data["umur"] + " " + data["skor"] + " " + data["aktif"]
tulis data["nilai"][2]
tulis tipe(data["kosong"])
tulis ke_json(peta {"a": 1, "b": [benar, kosong]})
tulis dari_json("{\"a\": 1}")["a"]
tulis dari_json("[1, 2]")[1]
tulis html_escape("<b>Halo & 'Dunia' \"x\"</b>")
`, `Budi 17 2.5 benar
3
kosong
{"a":1,"b":[true,null]}
1
2
&lt;b&gt;Halo &amp; &#39;Dunia&#39; &quot;x&quot;&lt;/b&gt;`)
}

func TestSystemBuiltins(t *testing.T) {
	t.Setenv("NUSA_UJI", "halo")

	expectOutput(t, `
tulis baca_env("NUSA_UJI")
tulis baca_env("NUSA_TIDAK_ADA", "bawaan")
tulis tipe(waktu_sekarang())
buat n = acak(10)
tulis n >= 0 dan n < 10
buat f = acak()
tulis f >= 0.0 dan f < 1.0
`, `halo
bawaan
angka
benar
benar`)
}

func TestTextBuiltins(t *testing.T) {
	expectOutput(t, `
tulis ganti("a-b-c", "-", "+")
tulis ganti("nusa", "a", "aa")
tulis terdalam("Halo Dunia", "Dunia")
tulis terdalam("Halo", "dunia")
tulis "[" + potong_kiri("   halo") + "]"
tulis "[" + potong_kanan("halo   ") + "]"
tulis "[" + potong_kiri("xxhalo", "x") + "]"
tulis "[" + potong_kanan("haloxx", "x") + "]"
`, `a+b+c
nusaa
benar
salah
[halo]
[halo]
[halo]
[halo]`)
}

func TestPilihStatement(t *testing.T) {
	expectOutput(t, `
pilih 3 {
    kasus 1 { tulis "satu" }
    kasus 3 { tulis "tiga" }
    bawaan { tulis "lain" }
}

# tanpa kecocokan dan tanpa bawaan: tidak ada yang dijalankan
pilih "b" { kasus "a" { tulis "A" } }

pilih "b" {
    kasus "a" { tulis "A" }
    bawaan { tulis "B" }
}

pilih [1, 2] {
    kasus [1, 2] { tulis "daftar" }
}

buat hasil = ""
untuk i dari 1 sampai 4 {
    pilih i % 2 {
        kasus 0 { hasil += "g" }
        kasus 1 { hasil += "j" }
    }
}
tulis hasil
`, "tiga\nB\ndaftar\njgjg")
}

func TestPilihWithReturn(t *testing.T) {
	expectOutput(t, `
fungsi namaHari(n) {
    pilih n {
        kasus 1 { kembali "Senin" }
        kasus 2 { kembali "Selasa" }
        bawaan { kembali "Tidak dikenal" }
    }
}
tulis namaHari(1)
tulis namaHari(2)
tulis namaHari(9)
`, "Senin\nSelasa\nTidak dikenal")
}

func TestNestedFunctionCalls(t *testing.T) {
	// Regresi: pemanggilan bersarang sempat salah memakai ')' milik
	// call dalam sebagai penutup call luar.
	expectOutput(t, `
fungsi tambah(a, b) { kembali a + b }
buat hasil = tambah(tambah(1, 2), tambah(3, 4))
tulis hasil
tulis jumlah(rentang(1, 101))
tulis panjang(gabung(["a", "b", "c"], "-"))
`, "10\n5050\n5")
}

func TestListMutation(t *testing.T) {
	expectOutput(t, `
buat angka = [1, 2]
tambahkan(angka, 3)
tulis angka
hapus(angka, 0)
tulis angka
angka[0] *= 10
tulis angka
`, "[1, 2, 3]\n[2, 3]\n[20, 3]")
}

func TestInput(t *testing.T) {
	out, result := executeWithInput(t, `
membaca nama
tulis "Halo " + nama
`, "Budi\n")
	if result != nil && result.Type() == runtime.ERROR_OBJ {
		t.Fatalf("galat runtime: %s", result.Inspect())
	}
	want := "> Halo Budi\n"
	if out != want {
		t.Errorf("output = %q, ingin %q", out, want)
	}
}

func TestRuntimeErrors(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{"bagi nol", `tulis 1 / 0`, "pembagian dengan nol"},
		{"variabel hilang", `tulis x`, "variabel 'x' tidak ditemukan"},
		{"indeks luar batas", `tulis [1][5]`, "di luar batas"},
		{"indeks negatif luar batas", `tulis [1][-2]`, "di luar batas"},
		{"argumen builtin", `tulis panjang()`, "membutuhkan 1 argumen"},
		{"operasi tipe salah", `tulis "a" - 1`, "tidak bisa dipakai"},
		{"ulang bukan angka", `ulang "x" { tulis 1 }`, "angka bulat"},
		{"konversi gagal", `tulis ke_angka("abc")`, "tidak bisa mengubah"},
		{"akar negatif", `tulis akar(-1)`, "negatif"},
		{"indeks tipe salah", `tulis 1[0]`, "tidak bisa diindeks"},
		{"parameter kurang", `fungsi f(a) { kembali a }
tulis f()`, "membutuhkan 1 parameter"},
		{"langkah nol", `untuk i dari 1 sampai 2 langkah 0 { tulis i }`, "langkah tidak boleh nol"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, result := execute(t, test.source)
			if result == nil || result.Type() != runtime.ERROR_OBJ {
				t.Fatalf("ingin galat runtime, dapat %#v", result)
			}
			if !strings.Contains(result.Inspect(), test.want) {
				t.Errorf("galat = %q, ingin mengandung %q", result.Inspect(), test.want)
			}
		})
	}
}

func TestAnotasiTipeDiterima(t *testing.T) {
	expectOutput(t, `
 buat nama: teks = "Budi"
 buat umur: angka = 25
 tetap PI: desimal = 3.14
 buat daftar_nama: daftar = ["a"]
 buat data: peta = peta { "x": 1 }
 buat bebas: apa_saja = 42

 fungsi sapa(nama: teks, umur: angka): teks {
     kembali "Halo " + nama
 }

 tulis sapa(nama, umur)
 tulis tipe(daftar_nama) + " " + tipe(data) + " " + tipe(bebas)
`, "Halo Budi\ndaftar peta angka")
}

func TestAnotasiTipeDitolak(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			"nilai variabel",
			`buat umur: angka = "teks"`,
			"nilai untuk 'umur' harus bertipe angka, mendapat teks",
		},
		{
			"argumen fungsi",
			"fungsi tambah(a: angka): angka { kembali a }\ntulis tambah(\"x\")",
			"argumen ke-1 fungsi 'tambah' harus bertipe angka, mendapat teks",
		},
		{
			"nilai kembalian",
			"fungsi balik(x: angka): teks { kembali x }\ntulis balik(5)",
			"fungsi 'balik' harus mengembalikan nilai bertipe teks, mendapat angka",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, result := execute(t, test.source)
			if result == nil || result.Type() != runtime.ERROR_OBJ {
				t.Fatalf("ingin galat runtime, dapat %#v", result)
			}
			if !strings.Contains(result.Inspect(), test.want) {
				t.Errorf("galat = %q, ingin mengandung %q", result.Inspect(), test.want)
			}
		})
	}
}

func TestAnotasiTipeKosongDanFungsi(t *testing.T) {
	expectOutput(t, `
 buat nilai_kosong: kosong = kosong
 fungsi tanpa_nilai() { }
 buat f: fungsi = tanpa_nilai
 tulis tipe(nilai_kosong) + " " + tipe(f)
`, "kosong fungsi")
}
