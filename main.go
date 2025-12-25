package main

import (
	"fmt"
)

/* --------------------------------------------*\
 | Program "Sort" Data Karyawan Tambang        |
 | Perbandingan dengan Iteratif dan Rekrusif   |
 | NIM : 1302190044 - Mochamad Aqsa Ridiansyah |
/----------------------------------------------*/ 
type Padamel struct {
	ID     int
	nama_padamel  string
	bagian string
	bayaran float64
}

/* ========================================================================
   | <Iteratif_InsrtSrt> = Sebagai "Sort" (part-of padamel) based on Slice |
   ========================================================================*/
func Iteratif_InsrtSrt(pgwi []Padamel) {
	for i := 1; i < len(pgwi); i++ {
		key := pgwi[i]
		j := i - 1
		for j >= 0 && pgwi[j].nama_padamel > key.nama_padamel {
			pgwi[j+1] = pgwi[j]
			j--
		}
		pgwi[j+1] = key
	}
}
/* ================================ End Func =============================== */
/* ========================================================================
   |   <Rekrusif_MrgSrt> = return irisan karyawan (based on nama_padamel) |
   ========================================================================*/
func Rekrusif_MrgSrt(pgwi []Padamel) []Padamel {
	if len(pgwi) <= 1 {
		return pgwi
	}

	mid := len(pgwi) / 2
	left := Rekrusif_MrgSrt(pgwi[:mid])
	right := Rekrusif_MrgSrt(pgwi[mid:])

	return merge(left, right)
}
/* ================================ End Func =============================== */
/* ========================================================================= */
func merge(left, right []Padamel) []Padamel {
	result := make([]Padamel, 0, len(left)+len(right))
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		if left[i].nama_padamel <= right[j].nama_padamel {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}

	result = append(result, left[i:]...)
	result = append(result, right[j:]...)

	return result
}
/* ================================ End Func =============================== */
/* ========================================================================= */
func MenampilkanPadamel(pgwi []Padamel) {
	for _, e := range pgwi {
		fmt.Printf("ID:%d Nama Pekerja:%s Bagian:%s Bayaran:%.2f\n", e.ID, e.nama_padamel, e.bagian, e.bayaran)
	}
}
/* ================================ End Func =============================== */
/* ========================================================================= */
func main() {
	pgwi := []Padamel{
		{ID: 3, nama_padamel: "Uchi", bagian: "Produksi", bayaran: 6500000},
		{ID: 1, nama_padamel: "Yudi", bagian: "QA", bayaran: 7000000},
		{ID: 4, nama_padamel: "Pandi", bagian: "Maintenance", bayaran: 6800000},
		{ID: 2, nama_padamel: "Yunus", bagian: "Produksi", bayaran: 6400000},
	}

	fmt.Println("Data awal:")
	MenampilkanPadamel(pgwi)
    /* ===========================================*/
    /* === Part Of Iteratif = "Insertion Sort" ===*/
    /* ===========================================*/
	iterSorted := make([]Padamel, len(pgwi))
	copy(iterSorted, pgwi)
	Iteratif_InsrtSrt(iterSorted)
	fmt.Println("\nInsertion Sortnya adalah:")
	MenampilkanPadamel(iterSorted)
    /* ===========================================*/
	/* === Part Of Rekrusif = "Merge Sort" ===*/
    /* ===========================================*/
	recSorted := Rekrusif_MrgSrt(pgwi)
	fmt.Println("\nMerge Sortnya adalah:")
	MenampilkanPadamel(recSorted)
    /* ===========================================*/
} // Padamel = Pegawai
/* ================================ End Program ============================ */
/* ========================================================================= */
