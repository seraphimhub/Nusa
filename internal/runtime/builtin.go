package runtime

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Builtin adalah fungsi yang disediakan runtime.
type Builtin struct {
	Name string
	Fn   func(args ...Object) Object
	// Konteks dipakai builtin yang membutuhkan akses ke runtime, misalnya
	// kudiag. Bila diisi, fungsi ini yang dipakai.
	Konteks func(r *Runtime, args ...Object) Object
}

func (b *Builtin) Type() ObjectType { return BUILTIN_OBJ }
func (b *Builtin) Inspect() string  { return "fungsi bawaan " + b.Name }

func newBuiltin(name string, fn func(args ...Object) Object) *Builtin {
	return &Builtin{Name: name, Fn: fn}
}

// newBuiltinKonteks membuat builtin yang menerima akses ke runtime.
func newBuiltinKonteks(name string, fn func(r *Runtime, args ...Object) Object) *Builtin {
	return &Builtin{Name: name, Konteks: fn}
}

func newBuiltins() map[string]*Builtin {
	list := []*Builtin{
		newBuiltin("panjang", builtinPanjang),
		newBuiltin("tipe", builtinTipe),
		newBuiltin("pesan", builtinPesan),
		newBuiltin("jejak", builtinJejak),
		newBuiltin("ada", builtinAda),
		newBuiltin("kunci", builtinKunci),
		newBuiltin("nilai", builtinNilai),
		newBuiltin("ambil", builtinAmbil),
		newBuiltin("ke_teks", builtinKeTeks),
		newBuiltin("ke_angka", builtinKeAngka),
		newBuiltin("ke_desimal", builtinKeDesimal),
		newBuiltin("huruf_besar", builtinHurufBesar),
		newBuiltin("huruf_kecil", builtinHurufKecil),
		newBuiltin("potong", builtinPotong),
		newBuiltin("cari", builtinCari),
		newBuiltin("pisah", builtinPisah),
		newBuiltin("gabung", builtinGabung),
		newBuiltin("ganti", builtinGanti),
		newBuiltin("terdalam", builtinTerdalam),
		newBuiltin("potong_kiri", builtinPotongKiri),
		newBuiltin("potong_kanan", builtinPotongKanan),
		newBuiltin("tambahkan", builtinTambahkan),
		newBuiltin("hapus", builtinHapus),
		newBuiltin("urutkan", builtinUrutkan),
		newBuiltin("balik", builtinBalik),
		newBuiltin("jumlah", builtinJumlah),
		newBuiltin("akar", builtinAkar),
		newBuiltin("pangkat", builtinPangkat),
		newBuiltin("bulat", builtinBulat),
		newBuiltin("lantai", builtinLantai),
		newBuiltin("langit", builtinLangit),
		newBuiltin("mutlak", builtinMutlak),
		newBuiltinKonteks("rentang", builtinRentang),
		newBuiltinKonteks("kudiag", builtinKudiag),
		newBuiltin("ke_json", dariJson),
		newBuiltin("dari_json", uraiJson),
		newBuiltin("urai_json", uraiJson),
		newBuiltin("html_escape", builtinHTMLEscape),
		newBuiltin("baca_file", bacaFile),
		newBuiltin("tulis_file", tulisFile),
		newBuiltin("baca_env", builtinBacaEnv),
		newBuiltin("waktu_sekarang", builtinWaktuSekarang),
		newBuiltin("acak", builtinAcak),
	}

	builtins := make(map[string]*Builtin, len(list))
	for _, b := range list {
		builtins[b.Name] = b
	}
	return builtins
}

// BuiltinNames mengembalikan nama seluruh fungsi bawaan. Perkakas analisis
// memakai daftar ini agar nama bawaan tidak dianggap variabel tak
// terdefinisi.
func BuiltinNames() []string {
	list := newBuiltins()
	nama := make([]string, 0, len(list))
	for name := range list {
		nama = append(nama, name)
	}
	sort.Strings(nama)
	return nama
}

func builtinPanjang(args ...Object) Object {
	if err := needArgs("panjang", args, 1); err != nil {
		return err
	}

	switch obj := args[0].(type) {
	case *String:
		return &Integer{Value: int64(runeLen(obj.Value))}
	case *List:
		return &Integer{Value: int64(len(obj.Elements))}
	case *Peta:
		return &Integer{Value: int64(obj.Panjang())}
	default:
		return builtinError("panjang() hanya menerima teks, daftar, atau peta; mendapat %s", typeName(args[0]))
	}
}

func builtinAda(args ...Object) Object {
	if err := needArgs("ada", args, 2); err != nil {
		return err
	}

	peta, ok := args[0].(*Peta)
	if !ok {
		return builtinError("ada() membutuhkan peta pada argumen pertama, mendapat %s", typeName(args[0]))
	}

	_, ditemukan, errObj := peta.Ambil(args[1])
	if errObj != nil {
		return errObj
	}
	return &Boolean{Value: ditemukan}
}

func builtinKunci(args ...Object) Object {
	if err := needArgs("kunci", args, 1); err != nil {
		return err
	}

	peta, ok := args[0].(*Peta)
	if !ok {
		return builtinError("kunci() membutuhkan peta, mendapat %s", typeName(args[0]))
	}
	return &List{Elements: peta.Kunci()}
}

func builtinNilai(args ...Object) Object {
	if err := needArgs("nilai", args, 1); err != nil {
		return err
	}

	peta, ok := args[0].(*Peta)
	if !ok {
		return builtinError("nilai() membutuhkan peta, mendapat %s", typeName(args[0]))
	}
	return &List{Elements: peta.Nilai()}
}

func builtinAmbil(args ...Object) Object {
	if err := needArgs("ambil", args, 3); err != nil {
		return err
	}

	peta, ok := args[0].(*Peta)
	if !ok {
		return builtinError("ambil() membutuhkan peta pada argumen pertama, mendapat %s", typeName(args[0]))
	}

	nilai, ditemukan, errObj := peta.Ambil(args[1])
	if errObj != nil {
		return errObj
	}
	if !ditemukan {
		return args[2]
	}
	return nilai
}

// objectGalat mengambil objek galat dari argumen, atau mengembalikan galat
// tipe yang jelas.
func objectGalat(nama string, args []Object) (*Error, *Error) {
	if err := needArgs(nama, args, 1); err != nil {
		return nil, err
	}
	galat, ok := args[0].(*GalatValue)
	if !ok {
		return nil, builtinError("%s() membutuhkan objek galat, mendapat %s", nama, typeName(args[0]))
	}
	return galat.Err, nil
}

func builtinPesan(args ...Object) Object {
	errObj, err := objectGalat("pesan", args)
	if err != nil {
		return err
	}
	return &String{Value: errObj.Message}
}

func builtinJejak(args ...Object) Object {
	errObj, err := objectGalat("jejak", args)
	if err != nil {
		return err
	}

	frames := make([]Object, 0, len(errObj.Trace))
	for _, frame := range errObj.Trace {
		frames = append(frames, &String{Value: fmt.Sprintf("%s (baris %d)", frame.Name, frame.Line)})
	}
	return &List{Elements: frames}
}

func builtinTipe(args ...Object) Object {
	if err := needArgs("tipe", args, 1); err != nil {
		return err
	}
	return &String{Value: typeName(args[0])}
}

func builtinKeTeks(args ...Object) Object {
	if err := needArgs("ke_teks", args, 1); err != nil {
		return err
	}
	if s, ok := args[0].(*String); ok {
		return s
	}
	return &String{Value: args[0].Inspect()}
}

func builtinKeAngka(args ...Object) Object {
	if err := needArgs("ke_angka", args, 1); err != nil {
		return err
	}

	switch obj := args[0].(type) {
	case *Integer:
		return obj
	case *Float:
		return &Integer{Value: int64(obj.Value)}
	case *String:
		value, err := strconv.ParseInt(strings.TrimSpace(obj.Value), 10, 64)
		if err != nil {
			return builtinError("ke_angka() tidak bisa mengubah %q menjadi angka", obj.Value)
		}
		return &Integer{Value: value}
	default:
		return builtinError("ke_angka() tidak bisa mengubah %s menjadi angka", typeName(args[0]))
	}
}

func builtinKeDesimal(args ...Object) Object {
	if err := needArgs("ke_desimal", args, 1); err != nil {
		return err
	}

	switch obj := args[0].(type) {
	case *Integer:
		return &Float{Value: float64(obj.Value)}
	case *Float:
		return obj
	case *String:
		value, err := strconv.ParseFloat(strings.TrimSpace(obj.Value), 64)
		if err != nil {
			return builtinError("ke_desimal() tidak bisa mengubah %q menjadi desimal", obj.Value)
		}
		return &Float{Value: value}
	default:
		return builtinError("ke_desimal() tidak bisa mengubah %s menjadi desimal", typeName(args[0]))
	}
}

func builtinHurufBesar(args ...Object) Object {
	if err := needArgs("huruf_besar", args, 1); err != nil {
		return err
	}
	s, ok := args[0].(*String)
	if !ok {
		return builtinError("huruf_besar() membutuhkan teks, mendapat %s", typeName(args[0]))
	}
	return &String{Value: strings.ToUpper(s.Value)}
}

func builtinHurufKecil(args ...Object) Object {
	if err := needArgs("huruf_kecil", args, 1); err != nil {
		return err
	}
	s, ok := args[0].(*String)
	if !ok {
		return builtinError("huruf_kecil() membutuhkan teks, mendapat %s", typeName(args[0]))
	}
	return &String{Value: strings.ToLower(s.Value)}
}

// potong(teks, mulai[, akhir]) memotong berdasarkan karakter (rune).
func builtinPotong(args ...Object) Object {
	if len(args) != 2 && len(args) != 3 {
		return builtinError("potong() membutuhkan 2 atau 3 argumen, diberikan %d", len(args))
	}

	s, ok := args[0].(*String)
	if !ok {
		return builtinError("potong() membutuhkan teks pada argumen pertama, mendapat %s", typeName(args[0]))
	}

	runes := []rune(s.Value)
	start, err := intArg("potong", args[1])
	if err != nil {
		return err
	}

	end := int64(len(runes))
	if len(args) == 3 {
		end, err = intArg("potong", args[2])
		if err != nil {
			return err
		}
	}

	from := clampIndex(int(start), len(runes))
	to := clampIndex(int(end), len(runes))
	if to < from {
		to = from
	}

	return &String{Value: string(runes[from:to])}
}

func builtinCari(args ...Object) Object {
	if err := needArgs("cari", args, 2); err != nil {
		return err
	}

	text, ok := args[0].(*String)
	if !ok {
		return builtinError("cari() membutuhkan teks pada argumen pertama, mendapat %s", typeName(args[0]))
	}
	sub, ok := args[1].(*String)
	if !ok {
		return builtinError("cari() membutuhkan teks pada argumen kedua, mendapat %s", typeName(args[1]))
	}

	byteIndex := strings.Index(text.Value, sub.Value)
	if byteIndex < 0 {
		return &Integer{Value: -1}
	}
	return &Integer{Value: int64(runeLen(text.Value[:byteIndex]))}
}

func builtinPisah(args ...Object) Object {
	if err := needArgs("pisah", args, 2); err != nil {
		return err
	}

	text, ok := args[0].(*String)
	if !ok {
		return builtinError("pisah() membutuhkan teks pada argumen pertama, mendapat %s", typeName(args[0]))
	}
	separator, ok := args[1].(*String)
	if !ok {
		return builtinError("pisah() membutuhkan teks pada argumen kedua, mendapat %s", typeName(args[1]))
	}

	parts := strings.Split(text.Value, separator.Value)
	elements := make([]Object, len(parts))
	for i, part := range parts {
		elements[i] = &String{Value: part}
	}
	return &List{Elements: elements}
}

func builtinGabung(args ...Object) Object {
	if len(args) != 1 && len(args) != 2 {
		return builtinError("gabung() membutuhkan 1 atau 2 argumen, diberikan %d", len(args))
	}

	list, ok := args[0].(*List)
	if !ok {
		return builtinError("gabung() membutuhkan daftar pada argumen pertama, mendapat %s", typeName(args[0]))
	}

	separator := ""
	if len(args) == 2 {
		s, ok := args[1].(*String)
		if !ok {
			return builtinError("gabung() membutuhkan teks sebagai pemisah, mendapat %s", typeName(args[1]))
		}
		separator = s.Value
	}

	parts := make([]string, len(list.Elements))
	for i, element := range list.Elements {
		if text, ok := element.(*String); ok {
			parts[i] = text.Value
		} else {
			parts[i] = element.Inspect()
		}
	}
	return &String{Value: strings.Join(parts, separator)}
}

// ganti(teks, lama, baru) mengganti semua kemunculan 'lama' dengan 'baru'.
func builtinGanti(args ...Object) Object {
	if err := needArgs("ganti", args, 3); err != nil {
		return err
	}

	text, ok := args[0].(*String)
	if !ok {
		return builtinError("ganti() membutuhkan teks pada argumen pertama, mendapat %s", typeName(args[0]))
	}
	lama, ok := args[1].(*String)
	if !ok {
		return builtinError("ganti() membutuhkan teks yang dicari pada argumen kedua, mendapat %s", typeName(args[1]))
	}
	baru, ok := args[2].(*String)
	if !ok {
		return builtinError("ganti() membutuhkan teks pengganti pada argumen ketiga, mendapat %s", typeName(args[2]))
	}

	return &String{Value: strings.ReplaceAll(text.Value, lama.Value, baru.Value)}
}

// terdalam(teks, bagian) melaporkan apakah 'teks' memuat 'bagian'.
func builtinTerdalam(args ...Object) Object {
	if err := needArgs("terdalam", args, 2); err != nil {
		return err
	}

	text, ok := args[0].(*String)
	if !ok {
		return builtinError("terdalam() membutuhkan teks pada argumen pertama, mendapat %s", typeName(args[0]))
	}
	bagian, ok := args[1].(*String)
	if !ok {
		return builtinError("terdalam() membutuhkan teks pada argumen kedua, mendapat %s", typeName(args[1]))
	}

	return &Boolean{Value: strings.Contains(text.Value, bagian.Value)}
}

// potong_kiri(teks[, karakter]) membuang spasi atau karakter tertentu di awal.
func builtinPotongKiri(args ...Object) Object {
	return potongSisi("potong_kiri", strings.TrimLeftFunc, args)
}

// potong_kanan(teks[, karakter]) membuang spasi atau karakter tertentu di akhir.
func builtinPotongKanan(args ...Object) Object {
	return potongSisi("potong_kanan", strings.TrimRightFunc, args)
}

func potongSisi(nama string, trim func(string, func(rune) bool) string, args []Object) Object {
	if len(args) != 1 && len(args) != 2 {
		return builtinError("%s() membutuhkan 1 atau 2 argumen, diberikan %d", nama, len(args))
	}

	text, ok := args[0].(*String)
	if !ok {
		return builtinError("%s() membutuhkan teks pada argumen pertama, mendapat %s", nama, typeName(args[0]))
	}

	if len(args) == 1 {
		return &String{Value: trim(text.Value, unicode.IsSpace)}
	}

	karakter, ok := args[1].(*String)
	if !ok {
		return builtinError("%s() membutuhkan teks pada argumen kedua, mendapat %s", nama, typeName(args[1]))
	}
	return &String{Value: trim(text.Value, func(r rune) bool {
		return strings.ContainsRune(karakter.Value, r)
	})}
}

func builtinTambahkan(args ...Object) Object {
	if err := needArgs("tambahkan", args, 2); err != nil {
		return err
	}

	list, ok := args[0].(*List)
	if !ok {
		return builtinError("tambahkan() membutuhkan daftar pada argumen pertama, mendapat %s", typeName(args[0]))
	}

	list.Elements = append(list.Elements, args[1])
	return list
}

func builtinHapus(args ...Object) Object {
	if err := needArgs("hapus", args, 2); err != nil {
		return err
	}

	switch target := args[0].(type) {
	case *List:
		index, err := resolveIndex(args[1], len(target.Elements))
		if err != nil {
			return builtinError("hapus(): %s", err.Error())
		}
		target.Elements = append(target.Elements[:index], target.Elements[index+1:]...)
		return target
	case *Peta:
		ditemukan, errObj := target.Hapus(args[1])
		if errObj != nil {
			return errObj
		}
		if !ditemukan {
			return builtinError("hapus(): kunci %s tidak ada di peta", repr(args[1]))
		}
		return target
	default:
		return builtinError("hapus() membutuhkan daftar atau peta pada argumen pertama, mendapat %s", typeName(args[0]))
	}
}

func builtinUrutkan(args ...Object) Object {
	if err := needArgs("urutkan", args, 1); err != nil {
		return err
	}

	list, ok := args[0].(*List)
	if !ok {
		return builtinError("urutkan() membutuhkan daftar, mendapat %s", typeName(args[0]))
	}
	if len(list.Elements) < 2 {
		return list
	}

	switch {
	case isNumeric(list.Elements[0]):
		for _, element := range list.Elements {
			if !isNumeric(element) {
				return builtinError("urutkan() tidak bisa mencampur angka dengan %s", typeName(element))
			}
		}
		sort.SliceStable(list.Elements, func(i, j int) bool {
			left, _ := toFloat64(list.Elements[i])
			right, _ := toFloat64(list.Elements[j])
			return left < right
		})
	case list.Elements[0].Type() == STRING_OBJ:
		for _, element := range list.Elements {
			if element.Type() != STRING_OBJ {
				return builtinError("urutkan() tidak bisa mencampur teks dengan %s", typeName(element))
			}
		}
		sort.SliceStable(list.Elements, func(i, j int) bool {
			return list.Elements[i].(*String).Value < list.Elements[j].(*String).Value
		})
	default:
		return builtinError("urutkan() hanya mendukung daftar angka atau daftar teks, mendapat %s", typeName(list.Elements[0]))
	}

	return list
}

func builtinBalik(args ...Object) Object {
	if err := needArgs("balik", args, 1); err != nil {
		return err
	}

	list, ok := args[0].(*List)
	if !ok {
		return builtinError("balik() membutuhkan daftar, mendapat %s", typeName(args[0]))
	}

	elements := make([]Object, len(list.Elements))
	for i, element := range list.Elements {
		elements[len(list.Elements)-1-i] = element
	}
	return &List{Elements: elements}
}

func builtinJumlah(args ...Object) Object {
	if err := needArgs("jumlah", args, 1); err != nil {
		return err
	}

	list, ok := args[0].(*List)
	if !ok {
		return builtinError("jumlah() membutuhkan daftar angka, mendapat %s", typeName(args[0]))
	}

	var intTotal int64
	var floatTotal float64
	allInts := true

	for _, element := range list.Elements {
		switch value := element.(type) {
		case *Integer:
			intTotal += value.Value
			floatTotal += float64(value.Value)
		case *Float:
			allInts = false
			floatTotal += value.Value
		default:
			return builtinError("jumlah() hanya menerima angka, mendapat %s", typeName(element))
		}
	}

	if allInts {
		return &Integer{Value: intTotal}
	}
	return &Float{Value: floatTotal}
}

func builtinAkar(args ...Object) Object {
	if err := needArgs("akar", args, 1); err != nil {
		return err
	}

	value, ok := toFloat64(args[0])
	if !ok {
		return builtinError("akar() membutuhkan angka, mendapat %s", typeName(args[0]))
	}
	if value < 0 {
		return builtinError("akar() tidak menerima angka negatif")
	}
	return &Float{Value: math.Sqrt(value)}
}

func builtinPangkat(args ...Object) Object {
	if err := needArgs("pangkat", args, 2); err != nil {
		return err
	}

	base, ok := toFloat64(args[0])
	if !ok {
		return builtinError("pangkat() membutuhkan angka pada argumen pertama, mendapat %s", typeName(args[0]))
	}
	exponent, ok := toFloat64(args[1])
	if !ok {
		return builtinError("pangkat() membutuhkan angka pada argumen kedua, mendapat %s", typeName(args[1]))
	}

	result := math.Pow(base, exponent)

	// Pertahankan hasil bulat untuk pangkat bilangan bulat non-negatif.
	if _, baseInt := args[0].(*Integer); baseInt {
		if _, expInt := args[1].(*Integer); expInt && exponent >= 0 &&
			result == math.Trunc(result) && math.Abs(result) <= math.MaxInt64 {
			return &Integer{Value: int64(result)}
		}
	}

	return &Float{Value: result}
}

func builtinBulat(args ...Object) Object {
	return roundBuiltin("bulat", math.Round, args)
}

func builtinLantai(args ...Object) Object {
	return roundBuiltin("lantai", math.Floor, args)
}

func builtinLangit(args ...Object) Object {
	return roundBuiltin("langit", math.Ceil, args)
}

func roundBuiltin(name string, round func(float64) float64, args []Object) Object {
	if err := needArgs(name, args, 1); err != nil {
		return err
	}
	value, ok := toFloat64(args[0])
	if !ok {
		return builtinError("%s() membutuhkan angka, mendapat %s", name, typeName(args[0]))
	}
	return &Integer{Value: int64(round(value))}
}

func builtinMutlak(args ...Object) Object {
	if err := needArgs("mutlak", args, 1); err != nil {
		return err
	}

	switch value := args[0].(type) {
	case *Integer:
		if value.Value < 0 {
			return &Integer{Value: -value.Value}
		}
		return value
	case *Float:
		return &Float{Value: math.Abs(value.Value)}
	default:
		return builtinError("mutlak() membutuhkan angka, mendapat %s", typeName(args[0]))
	}
}

// rentang(n), rentang(mulai, selesai[, langkah]) menghasilkan daftar angka.
func builtinRentang(r *Runtime, args ...Object) Object {
	if len(args) < 1 || len(args) > 3 {
		return builtinError("rentang() membutuhkan 1 sampai 3 argumen, diberikan %d", len(args))
	}

	start := int64(0)
	end, err := intArg("rentang", args[0])
	if err != nil {
		return err
	}
	step := int64(1)

	if len(args) >= 2 {
		start = end
		end, err = intArg("rentang", args[1])
		if err != nil {
			return err
		}
	}
	if len(args) == 3 {
		step, err = intArg("rentang", args[2])
		if err != nil {
			return err
		}
	}
	if step == 0 {
		return builtinError("rentang(): langkah tidak boleh nol")
	}

	// Hitung perkiraan jumlah elemen sebelum mengalokasikan apa pun.
	perkiraan := (float64(end) - float64(start)) / float64(step)
	if perkiraan < 0 {
		perkiraan = 0
	}
	if maks := r.limits.MaxListLen; maks > 0 && perkiraan > float64(maks) {
		return builtinError("rentang() akan membuat %.0f elemen, melebihi batas daftar %d",
			perkiraan, maks)
	}

	elements := []Object{}
	for i := start; (step > 0 && i < end) || (step < 0 && i > end); {
		if len(elements)%1024 == 0 {
			if errObj := r.cekKonteks(); errObj != nil {
				return errObj
			}
		}
		elements = append(elements, &Integer{Value: i})
		next := i + step
		if (step > 0 && next <= i) || (step < 0 && next >= i) {
			return builtinError("rentang(): rentang melewati batas angka")
		}
		i = next
	}
	return &List{Elements: elements}
}

// builtinKudiag mengembalikan ringkasan keadaan runtime: jumlah langkah
// eksekusi, kedalaman pemanggilan, dan jejak fungsi yang sedang aktif.
// Fungsi ini membantu menelusuri program yang looping atau rekursi dalam.
func builtinKudiag(r *Runtime, args ...Object) Object {
	if err := needArgs("kudiag", args, 0); err != nil {
		return err
	}

	var out strings.Builder
	fmt.Fprintf(&out, "langkah: %d\n", r.state.steps)
	fmt.Fprintf(&out, "kedalaman: %d\n", len(r.stack))
	fmt.Fprintf(&out, "variabel aktif: %d\n", len(r.env.store))

	if len(r.stack) > 0 {
		out.WriteString("jejak: ")
		for i, frame := range r.stack {
			if i > 0 {
				out.WriteString(" -> ")
			}
			out.WriteString(frame.Name)
		}
		out.WriteString("\n")
	}

	return &String{Value: out.String()}
}

func dariJson(args ...Object) Object {
	if err := needArgs("ke_json", args, 1); err != nil {
		return err
	}

	data, errObj := objekKeJSON(args[0], 0)
	if errObj != nil {
		return errObj
	}

	obj, err := json.Marshal(data)
	if err != nil {
		return builtinError("ke_json() gagal mengubah nilai ke JSON: %v", err)
	}
	return &String{Value: string(obj)}
}

// objekKeJSON mengubah objek runtime Nusa menjadi nilai yang bisa
// di-encoding json. Kedalaman dibatasi agar struktur melingkar tidak membuat
// proses kehabisan tumpukan.
func objekKeJSON(obj Object, depth int) (interface{}, *Error) {
	if depth > 100 {
		return nil, builtinError("ke_json() gagal: struktur terlalu dalam atau melingkar")
	}

	switch o := obj.(type) {
	case *Nil:
		return nil, nil
	case *String:
		return o.Value, nil
	case *Integer:
		return o.Value, nil
	case *Float:
		return o.Value, nil
	case *Boolean:
		return o.Value, nil
	case *List:
		hasil := make([]interface{}, len(o.Elements))
		for i, el := range o.Elements {
			v, errObj := objekKeJSON(el, depth+1)
			if errObj != nil {
				return nil, errObj
			}
			hasil[i] = v
		}
		return hasil, nil
	case *Peta:
		hasil := make(map[string]interface{}, o.Panjang())
		for _, hash := range o.urut {
			entri := o.entri[hash]
			kunci := entri.Kunci.Inspect()
			if s, ok := entri.Kunci.(*String); ok {
				kunci = s.Value
			}
			v, errObj := objekKeJSON(entri.Nilai, depth+1)
			if errObj != nil {
				return nil, errObj
			}
			hasil[kunci] = v
		}
		return hasil, nil
	default:
		return nil, builtinError("ke_json() tidak bisa mengubah %s menjadi JSON", typeName(obj))
	}
}

// uraiJson mengubah teks JSON menjadi nilai Nusa: peta, daftar, teks, angka,
// desimal, logika, atau kosong.
func uraiJson(args ...Object) Object {
	if err := needArgs("urai_json", args, 1); err != nil {
		return err
	}

	teks, ok := args[0].(*String)
	if !ok {
		return builtinError("urai_json() membutuhkan teks JSON, mendapat %s", typeName(args[0]))
	}

	dec := json.NewDecoder(strings.NewReader(teks.Value))
	dec.UseNumber()
	var data interface{}
	if err := dec.Decode(&data); err != nil {
		return builtinError("urai_json() gagal mengurai JSON: %v", err)
	}

	obj, errObj := jsonKeObjek(data)
	if errObj != nil {
		return errObj
	}
	return obj
}

// jsonKeObjek mengubah nilai hasil encoding/json menjadi objek runtime Nusa.
func jsonKeObjek(data interface{}) (Object, *Error) {
	switch v := data.(type) {
	case nil:
		return &Nil{}, nil
	case bool:
		return &Boolean{Value: v}, nil
	case string:
		return &String{Value: v}, nil
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return &Integer{Value: n}, nil
		}
		// Angka tanpa pecahan atau eksponen yang tidak muat di int64
		// adalah overflow, bukan alasan untuk membulatkan diam-diam.
		if !strings.ContainsAny(v.String(), ".eE") {
			return nil, builtinError("urai_json() angka bulat di luar jangkauan: %s", v.String())
		}
		f, err := v.Float64()
		if err != nil {
			return nil, builtinError("urai_json() angka tidak valid: %v", err)
		}
		return &Float{Value: f}, nil
	case []interface{}:
		elemen := make([]Object, len(v))
		for i, item := range v {
			obj, errObj := jsonKeObjek(item)
			if errObj != nil {
				return nil, errObj
			}
			elemen[i] = obj
		}
		return &List{Elements: elemen}, nil
	case map[string]interface{}:
		peta := NewPeta()
		kunci := make([]string, 0, len(v))
		for k := range v {
			kunci = append(kunci, k)
		}
		sort.Strings(kunci)
		for _, k := range kunci {
			obj, errObj := jsonKeObjek(v[k])
			if errObj != nil {
				return nil, errObj
			}
			if errObj := peta.Set(&String{Value: k}, obj); errObj != nil {
				return nil, errObj
			}
		}
		return peta, nil
	default:
		return nil, builtinError("urai_json() tipe JSON tidak dikenal: %T", data)
	}
}

// htmlEscape mengganti karakter khusus HTML agar teks pengguna tidak bisa
// menyisipkan tag atau skrip.
var htmlEscape = strings.NewReplacer(
	"&", "&amp;",
	"<", "&lt;",
	">", "&gt;",
	`"`, "&quot;",
	"'", "&#39;",
)

func builtinHTMLEscape(args ...Object) Object {
	if err := needArgs("html_escape", args, 1); err != nil {
		return err
	}

	teks, ok := args[0].(*String)
	if !ok {
		return builtinError("html_escape() membutuhkan teks, mendapat %s", typeName(args[0]))
	}
	return &String{Value: htmlEscape.Replace(teks.Value)}
}

func bacaFile(args ...Object) Object {
	if err := needArgs("baca_file", args, 1); err != nil {
		return err
	}

	filePath, ok := args[0].(*String)
	if !ok {
		return builtinError("baca_file() membutuhkan string (path file), mendapat %s", typeName(args[0]))
	}

	data, err := os.ReadFile(filePath.Value)
	if err != nil {
		return builtinError("baca_file() gagal membaca file %s: %v", filePath.Value, err)
	}
	return &String{Value: string(data)}
}

func tulisFile(args ...Object) Object {
	if len(args) < 2 || len(args) > 3 {
		return builtinError("tulis_file() membutuhkan 2 atau 3 argumen, diberikan %d", len(args))
	}

	filePath, ok := args[0].(*String)
	if !ok {
		return builtinError("tulis_file() membutuhkan string (path file) pada argumen pertama, mendapat %s", typeName(args[0]))
	}

	content, ok := args[1].(*String)
	if !ok {
		return builtinError("tulis_file() membutuhkan string (content) pada argumen kedua, mendapat %s", typeName(args[1]))
	}

	if err := os.WriteFile(filePath.Value, []byte(content.Value), 0o644); err != nil {
		return builtinError("tulis_file() gagal menulis file %s: %v", filePath.Value, err)
	}
	return &Integer{Value: 1}
}

// bacaEnv membaca variabel lingkungan. Argumen kedua opsional menjadi nilai
// bawaan bila variabel kosong.
func builtinBacaEnv(args ...Object) Object {
	if len(args) != 1 && len(args) != 2 {
		return builtinError("baca_env() membutuhkan 1 atau 2 argumen, diberikan %d", len(args))
	}

	nama, ok := args[0].(*String)
	if !ok {
		return builtinError("baca_env() membutuhkan teks (nama variabel), mendapat %s", typeName(args[0]))
	}

	nilai := os.Getenv(nama.Value)
	if nilai == "" && len(args) == 2 {
		bawaan, ok := args[1].(*String)
		if !ok {
			return builtinError("baca_env() membutuhkan teks sebagai nilai bawaan, mendapat %s", typeName(args[1]))
		}
		nilai = bawaan.Value
	}
	return &String{Value: nilai}
}

// waktuSekarang mengembalikan waktu saat ini dalam detik Unix.
func builtinWaktuSekarang(args ...Object) Object {
	if err := needArgs("waktu_sekarang", args, 0); err != nil {
		return err
	}
	return &Integer{Value: time.Now().Unix()}
}

// acak() menghasilkan desimal [0, 1), acak(n) menghasilkan angka [0, n).
func builtinAcak(args ...Object) Object {
	switch len(args) {
	case 0:
		return &Float{Value: rand.Float64()}
	case 1:
		batas, err := intArg("acak", args[0])
		if err != nil {
			return err
		}
		if batas <= 0 {
			return builtinError("acak() membutuhkan batas lebih besar dari nol, mendapat %d", batas)
		}
		return &Integer{Value: rand.Int63n(batas)}
	default:
		return builtinError("acak() membutuhkan 0 atau 1 argumen, diberikan %d", len(args))
	}
}

// --- Bantuan ---

func needArgs(name string, args []Object, count int) *Error {
	if len(args) != count {
		return builtinError("%s() membutuhkan %d argumen, diberikan %d", name, count, len(args))
	}
	return nil
}

func intArg(name string, arg Object) (int64, *Error) {
	value, ok := arg.(*Integer)
	if !ok {
		return 0, builtinError("%s() membutuhkan angka bulat, mendapat %s", name, typeName(arg))
	}
	return value.Value, nil
}

func builtinError(format string, args ...interface{}) *Error {
	return &Error{Message: fmt.Sprintf(format, args...)}
}

func clampIndex(index, length int) int {
	if index < 0 {
		index = length + index
	}
	if index < 0 {
		return 0
	}
	if index > length {
		return length
	}
	return index
}
