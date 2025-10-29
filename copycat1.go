package main

import (
	"fmt"
)

const MAX = 100

type Aktivitas struct {
	Tanggal                  string
	HematAir                 float64
	Berkendara               float64
	BuangSampahPadaTempatnya bool
	Poin                     float64
}

type User struct {
	Nama         string
	Umur         int
	ArrAktivitas [MAX]Aktivitas
	JumlahAkt    int
}

func createUser() User {
	var u User
	fmt.Print("Masukkan nama: ")
	fmt.Scanln(&u.Nama)
	fmt.Print("Masukkan umur: ")
	fmt.Scanln(&u.Umur)
	return u
}

func createActivity() Aktivitas {
	var a Aktivitas
	var tgl, bln, thn string
	var sampah int
	fmt.Print("Masukkan tanggal (angka, cth: 10): ")
	fmt.Scanln(&tgl)
	fmt.Print("Masukkan bulan (cth: April): ")
	fmt.Scanln(&bln)
	fmt.Print("Masukkan tahun (cth: 2024): ")
	fmt.Scanln(&thn)
	a.Tanggal = tgl + " " + bln + " " + thn

	fmt.Print("Masukkan jumlah air yang dihemat (liter): ")
	fmt.Scanln(&a.HematAir)
	fmt.Print("Masukkan jarak berkendara (km): ")
	fmt.Scanln(&a.Berkendara)
	fmt.Print("Apakah buang sampah pada tempatnya (1 = ya, 0 = tidak): ")
	fmt.Scanln(&sampah)
	a.BuangSampahPadaTempatnya = (sampah == 1)

	a.Poin = hitungPoin(a.HematAir, a.Berkendara, a.BuangSampahPadaTempatnya)

	return a
}

func inputArrOfAkt(u *User) {
	fmt.Print("Berapa banyak aktivitas yang ingin diinput? ")
	fmt.Scanln(&u.JumlahAkt)
	for i := 0; i < u.JumlahAkt; i++ {
		fmt.Println("\nAktivitas ke-", i+1, ":")
		u.ArrAktivitas[i] = createActivity()
	}
}

func outputArrOfAkt(u User) {
	fmt.Println("\n--- Data Aktivitas ---")
	for i := 0; i < u.JumlahAkt; i++ {
		a := u.ArrAktivitas[i]
		fmt.Printf("Tanggal: %s | Air: %.1fL | Kendaraan: %.1f km | Sampah: %t | Poin: %.1f\n",
			a.Tanggal, a.HematAir, a.Berkendara, a.BuangSampahPadaTempatnya, a.Poin)
	}
}

func hitungPoin(air float64, kendaraan float64, sampah bool) float64 {
	var poin float64 = 0
	batasKendaraan := 20.0

	poin += air * 2
	if kendaraan <= batasKendaraan {
		poin += kendaraan * 3
	}
	if sampah {
		poin += 5
	}
	return poin
}

func sortByHematAir(u *User) {
	for i := 0; i < u.JumlahAkt-1; i++ {
		for j := i + 1; j < u.JumlahAkt; j++ {
			if u.ArrAktivitas[i].HematAir < u.ArrAktivitas[j].HematAir {
				u.ArrAktivitas[i], u.ArrAktivitas[j] = u.ArrAktivitas[j], u.ArrAktivitas[i]
			}
		}
	}
}

func searchByRangeKendaraan(u User, min, max float64) {
	fmt.Println("\n--- Searching Berdasarkan Range Kendaraan ---")
	for i := 0; i < u.JumlahAkt; i++ {
		if u.ArrAktivitas[i].Berkendara >= min && u.ArrAktivitas[i].Berkendara <= max {
			a := u.ArrAktivitas[i]
			fmt.Printf("Tanggal: %s | Air: %.1fL | Kendaraan: %.1f km | Sampah: %t | Poin: %.1f\n",
				a.Tanggal, a.HematAir, a.Berkendara, a.BuangSampahPadaTempatnya, a.Poin)
		}
	}
}

func findMaxHematAir(u User) {
	fmt.Println("\n--- Aktivitas dengan Hemat Air Terbanyak ---")
	if u.JumlahAkt == 0 {
		fmt.Println("Tidak ada aktivitas.")
		return
	}
	maxIdx := 0
	for i := 1; i < u.JumlahAkt; i++ {
		if u.ArrAktivitas[i].HematAir > u.ArrAktivitas[maxIdx].HematAir {
			maxIdx = i
		}
	}
	a := u.ArrAktivitas[maxIdx]
	fmt.Printf("Tanggal: %s | Air: %.1fL | Kendaraan: %.1f km | Sampah: %t | Poin: %.1f\n",
		a.Tanggal, a.HematAir, a.Berkendara, a.BuangSampahPadaTempatnya, a.Poin)
}

func main() {
	user := createUser()
	inputArrOfAkt(&user)
	outputArrOfAkt(user)

	fmt.Println("\n--- Sorting berdasarkan Hemat Air ---")
	sortByHematAir(&user)
	outputArrOfAkt(user)

	var min, max float64
	fmt.Println("\n--- Searching Berdasarkan Range Kendaraan ---")
	fmt.Print("Masukkan jarak minimum: ")
	fmt.Scanln(&min)
	fmt.Print("Masukkan jarak maksimum: ")
	fmt.Scanln(&max)
	searchByRangeKendaraan(user, min, max)

	findMaxHematAir(user)
}
