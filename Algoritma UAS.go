
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	UKURAN = 4
	TOTAL_KOTAK = UKURAN * UKURAN
	BATAS_MENANG = 4
)

type Pemain struct {
	Nama   string
	Simbol string
	Skor   int
}

type Papan struct {
	Kotak [UKURAN][UKURAN]string
}

type Permainan struct {
	Papan   Papan
	Pemain  [2]Pemain
	Giliran int
	Input   *bufio.Reader
}

func tampilkanIdentitas() {
	fmt.Println("====================================")
	fmt.Println("       PROGRAM TIC TAC TOE")
	fmt.Println("====================================")
	fmt.Println("Nama  : MUH.RIZKY AlFAJRI")
	fmt.Println("NIM   : D0426506")
	fmt.Println("Kelas : SISTEM INFORMASI A")
	fmt.Println("====================================")
}

func (p *Papan) Reset() {
	for i := 0; i < UKURAN; i++ {
		for j := 0; j < UKURAN; j++ {
			p.Kotak[i][j] = ""
		}
	}
}

func (p Papan) Tampilkan() {
	fmt.Println()

	for i := 0; i < UKURAN; i++ {
		for j := 0; j < UKURAN; j++ {
			isi := p.Kotak[i][j]

			if isi == "" {
				isi = strconv.Itoa(i*UKURAN + j + 1)
			}

			fmt.Printf(" %2s ", isi)

			if j < UKURAN-1 {
				fmt.Print("|")
			}
		}

		fmt.Println()

		if i < UKURAN-1 {
			fmt.Println(strings.Repeat("-----+", UKURAN-1) + "-----")
		}
	}

	fmt.Println()
}

func (p *Papan) IsiKotak(posisi int, simbol string) bool {
	if posisi < 1 || posisi > TOTAL_KOTAK {
		return false
	}

	baris := (posisi - 1) / UKURAN
	kolom := (posisi - 1) % UKURAN

	if p.Kotak[baris][kolom] != "" {
		return false
	}

	p.Kotak[baris][kolom] = simbol
	return true
}

func (p Papan) CekMenang(simbol string) bool {
	arah := [4][2]int{
		{0, 1},
		{1, 0},
		{1, 1},
		{1, -1},
	}

	for i := 0; i < UKURAN; i++ {
		for j := 0; j < UKURAN; j++ {

			if p.Kotak[i][j] != simbol {
				continue
			}

			for _, a := range arah {
				jumlah := 1

				for langkah := 1; langkah < BATAS_MENANG; langkah++ {
					baris := i + a[0]*langkah
					kolom := j + a[1]*langkah

					if baris < 0 || baris >= UKURAN ||
						kolom < 0 || kolom >= UKURAN {
						break
					}

					if p.Kotak[baris][kolom] == simbol {
						jumlah++
					} else {
						break
					}
				}

				if jumlah >= BATAS_MENANG {
					return true
				}
			}
		}
	}

	return false
}

func (p Papan) CekPenuh() bool {
	for i := 0; i < UKURAN; i++ {
		for j := 0; j < UKURAN; j++ {
			if p.Kotak[i][j] == "" {
				return false
			}
		}
	}

	return true
}

func (g *Permainan) BacaInput(pesan string) string {
	fmt.Print(pesan)

	teks, err := g.Input.ReadString('\n')

	if err != nil && teks == "" {
		fmt.Println("\nProgram selesai.")
		os.Exit(0)
	}

	return strings.TrimSpace(teks)
}

func (g *Permainan) AturPemain() {
	fmt.Println("\n=== DATA PEMAIN ===")

	nama1 := g.BacaInput("Masukkan nama pemain 1 (X): ")
	nama2 := g.BacaInput("Masukkan nama pemain 2 (O): ")

	if nama1 == "" {
		nama1 = "Pemain 1"
	}

	if nama2 == "" {
		nama2 = "Pemain 2"
	}

	g.Pemain[0] = Pemain{Nama: nama1, Simbol: "X"}
	g.Pemain[1] = Pemain{Nama: nama2, Simbol: "O"}
}

func (g *Permainan) GantiGiliran() {
	g.Giliran = 1 - g.Giliran
}

func (g *Permainan) MainkanRonde() bool {
	g.Papan.Reset()

	for {
		g.Papan.Tampilkan()

		pemain := g.Pemain[g.Giliran]

		input := g.BacaInput(
			fmt.Sprintf("%s (%s), pilih kotak (1-16): ",
				pemain.Nama, pemain.Simbol),
		)

		posisi, err := strconv.Atoi(input)

		if err != nil {
			fmt.Println("Input harus berupa angka!")
			continue
		}

		if !g.Papan.IsiKotak(posisi, pemain.Simbol) {
			fmt.Println("Posisi tidak valid atau sudah terisi!")
			continue
		}

		if g.Papan.CekMenang(pemain.Simbol) {
			g.Papan.Tampilkan()

			fmt.Printf("\nSELAMAT! %s MENANG!\n", pemain.Nama)

			g.Pemain[g.Giliran].Skor++
			return true
		}

		if g.Papan.CekPenuh() {
			g.Papan.Tampilkan()
			fmt.Println("PERMAINAN SERI!")
			return false
		}

		g.GantiGiliran()
	}
}

func (g *Permainan) TampilkanSkor() {
	fmt.Println("\n====== HASIL SKOR ======")

	for _, pemain := range g.Pemain {
		fmt.Printf("%s (%s) : %d\n",
			pemain.Nama, pemain.Simbol, pemain.Skor)
	}

	fmt.Println("========================")
}

func (g *Permainan) Jalankan() {
	g.AturPemain()

	nomorRonde := 1

	for {
		fmt.Printf("\n========== RONDE %d ==========\n", nomorRonde)

		menang := g.MainkanRonde()

		if !menang {
			fmt.Println("Ronde diulang karena hasil seri.")
			nomorRonde++
			g.GantiGiliran()
			continue
		}

		g.TampilkanSkor()

		jawab := strings.ToLower(
			g.BacaInput("\nApakah ingin bermain lagi? (y/n): "),
		)

		if jawab != "y" {
			fmt.Println("\nTerima kasih telah bermain!")
			break
		}

		g.GantiGiliran()
		nomorRonde++
	}
}

func main() {
	tampilkanIdentitas()

	fmt.Printf("\nUkuran papan       : %dx%d\n", UKURAN, UKURAN)
	fmt.Printf("Simbol untuk menang: %d berurutan\n", BATAS_MENANG)
	fmt.Println("Arah kemenangan    : Horizontal, Vertikal, Diagonal")

	game := Permainan{
		Input: bufio.NewReader(os.Stdin),
	}

	game.Jalankan()
}
