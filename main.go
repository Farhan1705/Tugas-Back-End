package main

import "fmt"

func main() {
	jsonData := `{
		"id": "1",
		"name": "Abdul",
		"nim": "55124030",
		"gender": "male"
	}`

	var mhs Mahasiswa

	err := DecodeJSON(jsonData, &mhs)
	if err != nil {
		fmt.Println("Error saat decode JSON:", err)
		return
	}

	fmt.Println("Hasil decode JSON ke struct:")
	fmt.Println(mhs)

	dataMahasiswa := []Mahasiswa{
		{"1", "Abdul", "55124030", "male"},
		{"2", "Annisa", "55223043", "female"},
		{"3", "Aan", "55125003", "male"},
		{"4", "Sifa", "55124032", "female"},
		{"5", "Farhan", "55124021", "male"},
	}

	jsonOutput, err := EncodeJSON(dataMahasiswa)
	if err != nil {
		fmt.Println("Error saat encode JSON:", err)
		return
	}

	fmt.Println("\nHasil encode slice struct ke JSON:")
	fmt.Println(jsonOutput)
}
