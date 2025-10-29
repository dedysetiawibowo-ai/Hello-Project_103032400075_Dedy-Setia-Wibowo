package main

import "fmt"

const MAX = 100

type Aktivitas struct {
	Tanggal                    string
	HematAir                   float64
	Berkendara                 float64
	BuangSampahPadaTempatnya  bool
	Poin                       float64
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

func hitungPoin(air, kendaraan float64, sampah bool) float64 {
    poin := air * 2
    
    if kendaraan < 5 {
        poin += 15
    } else if kendaraan <= 12 {
        poin += 7
    } else {
        poin -= 5
        fmt.Println("Warning: Jarak kendara terlalu jauh (>12km)!")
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
				u.ArrAktivitas[i], u.ArrAktivitas[j] = u.ArrAktivitas[j], u.ArrAktivitas[i] //selection sort
			}
		}
	}
}

func findMostGreenRide(u User) {
    if u.JumlahAkt == 0 {
        fmt.Println("Tidak ada aktivitas.")
        return
    }
    
    // Cari jarak terendah
    minIdx := 0
    for i := 1; i < u.JumlahAkt; i++ {
        if u.ArrAktivitas[i].Berkendara < u.ArrAktivitas[minIdx].Berkendara {
            minIdx = i //sequential search 
        }
    }
    
    a := u.ArrAktivitas[minIdx]
    fmt.Println("\n--- Aktivitas dengan Jarak Paling Hijau (Terpendek) ---")
    fmt.Printf("Tanggal: %s | Air: %.1fL | Kendaraan: %.1f km | Sampah: %t | Poin: %.1f\n",
        a.Tanggal, a.HematAir, a.Berkendara, a.BuangSampahPadaTempatnya, a.Poin)
}

func findMaxHematAir(u User) {
	fmt.Println("\n--- Aktivitas dengan Hemat Air Terbanyak (Binary Search) ---")
	if u.JumlahAkt == 0 {
		fmt.Println("Tidak ada aktivitas.")
		return
	}

	// Karena sudah disort descending berdasarkan HematAir, index ke-0 adalah yang terbesar
	a := u.ArrAktivitas[0]
	fmt.Printf("Tanggal: %s | Air: %.1fL | Kendaraan: %.1f km | Sampah: %t | Poin: %.1f\n",
		a.Tanggal, a.HematAir, a.Berkendara, a.BuangSampahPadaTempatnya, a.Poin) //binary search
}

func feedbackMotivasi(u User) {
    if u.JumlahAkt == 0 {
        fmt.Println("Error: Belum ada aktivitas!")
        return
    }

    // Insertion sort berdasarkan Poin
    for i := 1; i < u.JumlahAkt; i++ {
        temp := u.ArrAktivitas[i]
        j := i - 1
        for j >= 0 && u.ArrAktivitas[j].Poin > temp.Poin {
            u.ArrAktivitas[j+1] = u.ArrAktivitas[j]
            j--
        }
        u.ArrAktivitas[j+1] = temp
    }

    minAkt := u.ArrAktivitas[0]
    maxAkt := u.ArrAktivitas[u.JumlahAkt-1]

    // Feedback untuk POIN TERTINGGI
    fmt.Printf("\n📅 Pada tanggal %s (Poin Tertinggi):\n", maxAkt.Tanggal)
    switch {
    case maxAkt.Poin < 10:
        fmt.Println("💔 Kamu masih menyakiti bumi!")
    case maxAkt.Poin <= 22:
        fmt.Println("🌱 Kamu sudah baik!")
    default:
        fmt.Println("🌟 Kamu PAHLAWAN penghijauan!")
    }

    // Feedback untuk POIN TERENDAH
    fmt.Printf("\n📅 Pada tanggal %s (Poin Terendah):\n", minAkt.Tanggal)
    switch {
    case minAkt.Poin < 10:
        fmt.Println("💔 Ayo tingkatkan lagi!")
    case minAkt.Poin <= 22:
        fmt.Println("🌱 Lumayan, bisa lebih baik!")
    default:
        fmt.Println("🌟 Pertahankan!")
    }
}

func main() {
    user := createUser()
    inputArrOfAkt(&user)  // Input data

    // Langsung sorting & output sekali saja
    fmt.Println("\n--- Data Aktivitas (Sorted by Hemat Air) ---")
    sortByHematAir(&user)
    outputArrOfAkt(user)  // Output setelah sorting

    findMostGreenRide(user)
    findMaxHematAir(user)
    feedbackMotivasi(user)  // Feedback berdasarkan poin max & min
}