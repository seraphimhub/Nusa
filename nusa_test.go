package nusa_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seraphimhub/Nusa"
)

func TestCompileDanJalankan(t *testing.T) {
	program, err := nusa.Compile(`
fungsi sapa(nama) {
    kembali "Halo " + nama
}

tulis sapa("Dunia")
`)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	var keluar bytes.Buffer
	rt := nusa.NewRuntime(&keluar, nil)
	if err := rt.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if got := keluar.String(); got != "Halo Dunia\n" {
		t.Errorf("keluaran = %q, ingin %q", got, "Halo Dunia\n")
	}
}

func TestCompileGalat(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{"parsing", "fungsi f( {", "galat parsing"},
		{"leksikal", "tulis @", "galat leksikal"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := nusa.Compile(test.source)
			if err == nil {
				t.Fatalf("ingin galat, dapat nil")
			}
			if !strings.Contains(err.Error(), test.want) {
				t.Errorf("galat = %q, ingin mengandung %q", err.Error(), test.want)
			}
		})
	}
}

func TestSetGlobalMenyuntikNilai(t *testing.T) {
	program, err := nusa.Compile(`tulis "Halo " + nama + ", umur " + ke_teks(umur)`)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	var keluar bytes.Buffer
	rt := nusa.NewRuntime(&keluar, nil)
	rt.SetGlobal("nama", nusa.Text("Budi"))
	rt.SetGlobal("umur", nusa.Number(17))

	if err := rt.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	want := "Halo Budi, umur 17\n"
	if got := keluar.String(); got != want {
		t.Errorf("keluaran = %q, ingin %q", got, want)
	}

	nilai, ok := rt.Global("nama")
	if !ok {
		t.Fatalf("Global('nama') tidak ditemukan")
	}
	if nilai == (nusa.Value{}) {
		t.Errorf("nilai global kosong")
	}
}

func TestRuntimeTerpisahTidakBocor(t *testing.T) {
	program, err := nusa.Compile(`tulis nama`)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	var pertama bytes.Buffer
	rt1 := nusa.NewRuntime(&pertama, nil)
	rt1.SetGlobal("nama", nusa.Text("Budi"))
	if err := rt1.Execute(program); err != nil {
		t.Fatalf("Execute rt1: %v", err)
	}

	// Runtime kedua tidak menerima nilai dari runtime pertama.
	var kedua bytes.Buffer
	rt2 := nusa.NewRuntime(&kedua, nil)
	err = rt2.Execute(program)
	if err == nil {
		t.Fatalf("ingin galat variabel tidak ditemukan, dapat nil")
	}
	if !strings.Contains(err.Error(), "tidak ditemukan") {
		t.Errorf("galat = %q", err.Error())
	}
}

func TestProgramBisaDipakaiUlang(t *testing.T) {
	program, err := nusa.Compile(`tulis nama`)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	for _, nama := range []string{"Budi", "Sari"} {
		var keluar bytes.Buffer
		rt := nusa.NewRuntime(&keluar, nil)
		rt.SetGlobal("nama", nusa.Text(nama))
		if err := rt.Execute(program); err != nil {
			t.Fatalf("Execute: %v", err)
		}
		want := nama + "\n"
		if got := keluar.String(); got != want {
			t.Errorf("keluaran = %q, ingin %q", got, want)
		}
	}
}

func TestGalatRuntimeDilaporkan(t *testing.T) {
	program, err := nusa.Compile("tulis 1 / 0")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	var keluar bytes.Buffer
	rt := nusa.NewRuntime(&keluar, nil)
	err = rt.Execute(program)
	if err == nil {
		t.Fatalf("ingin galat, dapat nil")
	}

	var nusaErr *nusa.Error
	if !asNusaError(err, &nusaErr) {
		t.Fatalf("galat bukan *nusa.Error: %T", err)
	}
	if nusaErr.Message != "pembagian dengan nol" {
		t.Errorf("pesan = %q", nusaErr.Message)
	}
	if nusaErr.Line != 1 {
		t.Errorf("baris = %d, ingin 1", nusaErr.Line)
	}
}

// asNusaError adalah helpers pemeriksa tipe untuk menghindari import
// errors.As pada setiap subtest.
func asNusaError(err error, target **nusa.Error) bool {
	e, ok := err.(*nusa.Error)
	if !ok {
		return false
	}
	*target = e
	return true
}

func TestNilaiPetaDanDaftar(t *testing.T) {
	program, err := nusa.Compile(`
untuk k, v dalam data {
    tulis k + "=" + v
}
tulis panjang(daftar)
`)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	var keluar bytes.Buffer
	rt := nusa.NewRuntime(&keluar, nil)
	rt.SetGlobal("data", nusa.Map(map[string]nusa.Value{
		"nama": nusa.Text("Budi"),
	}))
	rt.SetGlobal("daftar", nusa.List(nusa.Number(1), nusa.Number(2)))

	if err := rt.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	want := "nama=Budi\n2\n"
	if got := keluar.String(); got != want {
		t.Errorf("keluaran = %q, ingin %q", got, want)
	}
}

func TestModulDapatDiimpor(t *testing.T) {
	dir := t.TempDir()
	modulPath := filepath.Join(dir, "util.nusa")
	isi := "fungsi sapa(nama) {\n    kembali \"Halo \" + nama\n}\n"
	if err := os.WriteFile(modulPath, []byte(isi), 0o644); err != nil {
		t.Fatalf("tulis modul: %v", err)
	}

	program, err := nusa.Compile("impor \"util.nusa\"\ntulis sapa(\"Dunia\")")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	var keluar bytes.Buffer
	rt := nusa.NewRuntime(&keluar, nil)
	rt.EnableModules(dir)

	if err := rt.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	want := "Hello Dunia\n"
	got := keluar.String()
	if got != want && got != "Halo Dunia\n" {
		t.Errorf("keluaran = %q, ingin %q", got, "Halo Dunia\n")
	}
}

func TestBatasUkuranNilai(t *testing.T) {
	tests := []struct {
		name   string
		source string
		limits nusa.Limits
		want   string
	}{
		{
			name:   "rentang raksasa",
			source: "tulis panjang(rentang(2000000000))",
			want:   "batas daftar",
		},
		{
			name:   "penggandaan teks",
			source: "buat s = \"a\"\nulang 40 { s = s + s }\ntulis panjang(s)",
			want:   "batas ukuran teks",
		},
		{
			name:   "literal daftar",
			source: "buat d = [1, 2, 3]",
			limits: nusa.Limits{MaxListLen: 2, MaxStringLen: 100, MaxSteps: 10000},
			want:   "batas ukuran daftar",
		},
		{
			name:   "literal peta",
			source: "buat p = peta {\"a\": 1, \"b\": 2, \"c\": 3}",
			limits: nusa.Limits{MaxMapLen: 2, MaxStringLen: 100, MaxSteps: 10000},
			want:   "batas ukuran peta",
		},
		{
			name:   "literal teks",
			source: "buat s = \"abcd\"",
			limits: nusa.Limits{MaxStringLen: 3, MaxListLen: 10, MaxMapLen: 10, MaxSteps: 10000},
			want:   "batas ukuran teks",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program, err := nusa.Compile(test.source)
			if err != nil {
				t.Fatalf("Compile: %v", err)
			}

			rt := nusa.NewRuntime(nil, nil)
			if test.limits != (nusa.Limits{}) {
				rt.SetLimits(test.limits)
			}

			err = rt.Execute(program)
			if err == nil {
				t.Fatalf("ingin galat %q, dapat nil", test.want)
			}
			if !strings.Contains(err.Error(), test.want) {
				t.Errorf("galat = %q, ingin mengandung %q", err.Error(), test.want)
			}
		})
	}
}

func TestExecuteContextTimeout(t *testing.T) {
	program, err := nusa.Compile("selama benar {\n}\n")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	rt := nusa.NewRuntime(nil, nil)
	rt.SetLimits(nusa.Limits{MaxSteps: 0, MaxDepth: 100, MaxStringLen: 1000, MaxListLen: 1000, MaxMapLen: 1000})

	ctx, batal := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer batal()

	start := time.Now()
	err = rt.ExecuteContext(ctx, program)
	if err == nil {
		t.Fatal("ingin galat timeout, dapat nil")
	}
	if !strings.Contains(err.Error(), "dibatalkan") {
		t.Errorf("galat = %q, ingin menyebut pembatalan", err.Error())
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("eksekusi tidak berhenti cepat: %v", elapsed)
	}
}

func TestSetGlobalMenyalinNilai(t *testing.T) {
	bersarang := nusa.List(nusa.List(nusa.Number(1)))
	petaBersarang := nusa.Map(map[string]nusa.Value{
		"daftar": nusa.List(nusa.Number(1)),
	})

	tests := []struct {
		name   string
		source string
		global string
		value  nusa.Value
	}{
		{
			name:   "daftar bersarang",
			source: "buat d = luar[0]\ntambahkan(d, 2)\ntulis panjang(luar[0])",
			global: "luar",
			value:  bersarang,
		},
		{
			name:   "peta bersarang",
			source: "tambahkan(data[\"daftar\"], 2)\ntulis panjang(data[\"daftar\"])",
			global: "data",
			value:  petaBersarang,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program, err := nusa.Compile(test.source)
			if err != nil {
				t.Fatalf("Compile: %v", err)
			}

			for i := 0; i < 2; i++ {
				var keluar bytes.Buffer
				rt := nusa.NewRuntime(&keluar, nil)
				rt.SetGlobal(test.global, test.value)
				if err := rt.Execute(program); err != nil {
					t.Fatalf("Execute ke-%d: %v", i+1, err)
				}
				if got := keluar.String(); got != "2\n" {
					t.Errorf("eksekusi ke-%d: keluaran = %q, ingin %q", i+1, got, "2\n")
				}
			}
		})
	}
}

func TestSetGlobalTidakMenimpaKonstanta(t *testing.T) {
	var out bytes.Buffer
	rt := nusa.NewRuntime(&out, nil)

	deklarasi, err := nusa.Compile(`tetap VERSI = "asli"`)
	if err != nil {
		t.Fatalf("Compile deklarasi: %v", err)
	}
	if err := rt.Execute(deklarasi); err != nil {
		t.Fatalf("Execute deklarasi: %v", err)
	}

	rt.SetGlobal("VERSI", nusa.Text("dari host"))

	pakai, err := nusa.Compile(`tulis VERSI`)
	if err != nil {
		t.Fatalf("Compile pakai: %v", err)
	}
	if err := rt.Execute(pakai); err != nil {
		t.Fatalf("Execute pakai: %v", err)
	}

	if got := out.String(); got != "asli\n" {
		t.Errorf("keluaran = %q, ingin %q", got, "asli\n")
	}
}

func TestModulBerbagiBatasEksekusi(t *testing.T) {
	dir := t.TempDir()
	berat := "buat i = 0\nselama i < 100000 {\n    i += 1\n}\nfungsi hasil() { kembali i }\n"
	if err := os.WriteFile(filepath.Join(dir, "berat.nusa"), []byte(berat), 0o644); err != nil {
		t.Fatalf("tulis modul: %v", err)
	}

	program, err := nusa.Compile("impor \"berat.nusa\"\ntulis hasil()")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	rt := nusa.NewRuntime(nil, nil)
	rt.SetLimits(nusa.Limits{MaxSteps: 100})
	rt.EnableModules(dir)

	err = rt.Execute(program)
	if err == nil {
		t.Fatal("ingin galat batas eksekusi dari modul, dapat nil")
	}
	if !strings.Contains(err.Error(), "batas eksekusi") {
		t.Errorf("galat = %q, ingin menyebut batas eksekusi", err.Error())
	}
}

func TestModulBerbagiPrompt(t *testing.T) {
	dir := t.TempDir()
	isi := "membaca nama\ntulis \"Halo \" + nama\n"
	if err := os.WriteFile(filepath.Join(dir, "tanya.nusa"), []byte(isi), 0o644); err != nil {
		t.Fatalf("tulis modul: %v", err)
	}

	program, err := nusa.Compile("impor \"tanya.nusa\"")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	var keluar bytes.Buffer
	var prompt bytes.Buffer
	rt := nusa.NewRuntime(&keluar, strings.NewReader("Budi\n"))
	rt.SetPromptWriter(&prompt)
	rt.EnableModules(dir)

	if err := rt.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got := keluar.String(); got != "Halo Budi\n" {
		t.Errorf("keluaran = %q, ingin %q", got, "Halo Budi\n")
	}
	if got := prompt.String(); got != "> " {
		t.Errorf("prompt = %q, ingin %q", got, "> ")
	}
}

func TestModulBerbagiBufferMasukan(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "baca.nusa"), []byte("fungsi baca() {\n    membaca a\n    kembali a\n}\n"), 0o644); err != nil {
		t.Fatalf("tulis modul: %v", err)
	}

	program, err := nusa.Compile("impor \"baca.nusa\"\nbuat a = baca()\nmembaca b\ntulis a + \",\" + b")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	var keluar bytes.Buffer
	var prompt bytes.Buffer
	rt := nusa.NewRuntime(&keluar, strings.NewReader("satu\ndua\n"))
	rt.SetPromptWriter(&prompt)
	rt.EnableModules(dir)

	if err := rt.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got := keluar.String(); got != "satu,dua\n" {
		t.Errorf("keluaran = %q, ingin %q", got, "satu,dua\n")
	}
	if got := prompt.String(); got != "> > " {
		t.Errorf("prompt = %q, ingin %q", got, "> > ")
	}
}

func TestCacheModulTidakBocorAntarRuntime(t *testing.T) {
	dir := t.TempDir()
	isi := "buat n = 0\nfungsi naik() {\n    n += 1\n    kembali n\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "penghitung.nusa"), []byte(isi), 0o644); err != nil {
		t.Fatalf("tulis modul: %v", err)
	}

	program, err := nusa.Compile("impor \"penghitung.nusa\"\ntulis naik()")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	for i := 0; i < 2; i++ {
		var keluar bytes.Buffer
		rt := nusa.NewRuntime(&keluar, nil)
		rt.EnableModules(dir)
		if err := rt.Execute(program); err != nil {
			t.Fatalf("Execute ke-%d: %v", i+1, err)
		}
		if got := keluar.String(); got != "1\n" {
			t.Errorf("runtime ke-%d: keluaran = %q, ingin %q", i+1, got, "1\n")
		}
	}
}

func TestCompileFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "halo.nusa")
	if err := os.WriteFile(path, []byte("tulis \"halo\"\n"), 0o644); err != nil {
		t.Fatalf("tulis berkas: %v", err)
	}

	program, err := nusa.CompileFile(path)
	if err != nil {
		t.Fatalf("CompileFile: %v", err)
	}

	var keluar bytes.Buffer
	rt := nusa.NewRuntime(&keluar, nil)
	if err := rt.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got := keluar.String(); got != "halo\n" {
		t.Errorf("keluaran = %q, ingin %q", got, "halo\n")
	}
}

func TestCompileFileTidakAda(t *testing.T) {
	_, err := nusa.CompileFile(filepath.Join(t.TempDir(), "hilang.nusa"))
	if err == nil {
		t.Fatalf("ingin galat, dapat nil")
	}
	if !strings.Contains(err.Error(), "tidak bisa dibaca") {
		t.Errorf("galat = %q", err.Error())
	}
}

func TestExecuteProgramKosong(t *testing.T) {
	rt := nusa.NewRuntime(nil, nil)
	if err := rt.Execute(nil); err == nil {
		t.Fatalf("ingin galat, dapat nil")
	}
}

func TestPromptTerpisahDariKeluaran(t *testing.T) {
	program, err := nusa.Compile("membaca nama\ntulis \"halo \" + nama")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	var keluar bytes.Buffer
	var prompt bytes.Buffer
	rt := nusa.NewRuntime(&keluar, strings.NewReader("Budi\n"))
	rt.SetPromptWriter(&prompt)

	if err := rt.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if got := keluar.String(); got != "halo Budi\n" {
		t.Errorf("keluaran = %q, ingin %q", got, "halo Budi\n")
	}
	if got := prompt.String(); got != "> " {
		t.Errorf("prompt = %q, ingin %q", got, "> ")
	}
}

func TestBatasLangkah(t *testing.T) {
	program, err := nusa.Compile("buat i = 0\nselama benar {\n    i += 1\n}")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	rt := nusa.NewRuntime(nil, nil)
	rt.SetLimits(nusa.Limits{MaxDepth: 100, MaxSteps: 5000})

	err = rt.Execute(program)
	if err == nil {
		t.Fatalf("ingin galat, dapat nil")
	}
	if !strings.Contains(err.Error(), "batas eksekusi terlampaui") {
		t.Errorf("galat = %q", err.Error())
	}
}
