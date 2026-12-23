package runtime

import "testing"

func TestSalinDalamSiklus(t *testing.T) {
	asal := &List{}
	asal.Elements = []Object{asal, &Integer{Value: 1}}

	salinan, ok := salinDalam(asal).(*List)
	if !ok {
		t.Fatalf("salinan bukan *List: %T", salinDalam(asal))
	}
	if salinan == asal {
		t.Fatal("salinan masih objek yang sama")
	}
	if len(salinan.Elements) != 2 {
		t.Fatalf("panjang salinan = %d, ingin 2", len(salinan.Elements))
	}
	if salinan.Elements[0] != salinan {
		t.Error("siklus tidak dipertahankan di dalam salinan")
	}
	if asal.Elements[0] != asal {
		t.Error("asal ikut berubah")
	}
}

func TestSalinDalamPeta(t *testing.T) {
	asal := NewPeta()
	if err := asal.Set(&String{Value: "k"}, &List{Elements: []Object{&Integer{Value: 7}}}); err != nil {
		t.Fatal(err)
	}

	salinan, ok := salinDalam(asal).(*Peta)
	if !ok {
		t.Fatalf("salinan bukan *Peta: %T", salinDalam(asal))
	}
	if salinan == asal {
		t.Fatal("salinan masih objek yang sama")
	}

	nilai, ada, errObj := salinan.Ambil(&String{Value: "k"})
	if errObj != nil || !ada {
		t.Fatalf("kunci hilang pada salinan: ada=%v err=%v", ada, errObj)
	}
	daftar, ok := nilai.(*List)
	if !ok || len(daftar.Elements) != 1 {
		t.Fatalf("nilai salinan salah: %T", nilai)
	}
}
