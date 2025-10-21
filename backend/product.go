package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	ImageBytes  []byte  `json:"image"`
	Description string  `json:"description"`
}

func loadImage(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("Error loading %s: %v\n", path, err)
		return []byte{}
	}
	return data
}

func sendProduct(c *gin.Context) {
	products := []Product{
		{
			ID:          "P001",
			Name:        "Wireless Headphone",
			Price:       1327241,
			ImageBytes:  loadImage("images/headphone.png"),
			Description: "Headphone nirkabel dengan peredam bising dan desain ergonomis.",
		},
		{
			ID:          "P002",
			Name:        "Smartwatch Pro",
			Price:       2478405,
			ImageBytes:  loadImage("images/smartwatch.png"),
			Description: "Jam tangan pintar tahan air dengan GPS dan monitor detak jantung.",
		},
		{
			ID:          "P003",
			Name:        "Modular Backpack",
			Price:       979810,
			ImageBytes:  loadImage("images/bag.png"),
			Description: "Ransel modular dengan kompartemen laptop dan ekspansi fleksibel.",
		},
		{
			ID:          "P004",
			Name:        "Ergonomic Chair",
			Price:       3298410,
			ImageBytes:  loadImage("images/chair.png"),
			Description: "Kursi kerja ergonomis dengan dukungan lumbar dan sandaran kepala.",
		},
		{
			ID:          "P005",
			Name:        "Bluetooth Speaker",
			Price:       746550,
			ImageBytes:  loadImage("images/speaker.png"),
			Description: "Speaker portabel dengan suara jernih dan konektivitas Bluetooth.",
		},
		{
			ID:          "P006",
			Name:        "Gaming Mouse",
			Price:       497541,
			ImageBytes:  loadImage("images/mouse.png"),
			Description: "Mouse gaming presisi tinggi dengan pencahayaan RGB dan DPI variabel.",
		},
		{
			ID:          "P007",
			Name:        "LED Desk Lamp",
			Price:       572355,
			ImageBytes:  loadImage("images/lamp.png"),
			Description: "Lampu meja LED hemat energi dengan pengaturan kecerahan.",
		},
		{
			ID:          "P008",
			Name:        "Portable SSD 1TB",
			Price:       1807310,
			ImageBytes:  loadImage("images/ssd.png"),
			Description: "SSD portabel 1TB dengan kecepatan baca/tulis tinggi dan desain ringkas.",
		},
		{
			ID:          "P009",
			Name:        "Fitness Tracker",
			Price:       1477510,
			ImageBytes:  loadImage("images/tracker.png"),
			Description: "Pelacak kebugaran dengan penghitungan langkah, kalori, dan tidur.",
		},
		{
			ID:          "P010",
			Name:        "Noise-Canceling Earbuds",
			Price:       1144710,
			ImageBytes:  loadImage("images/earbuds.png"),
			Description: "Earbud dengan fitur peredam bising dan daya tahan baterai tinggi.",
		},
	}
	// log.Println(products)
	c.JSON(http.StatusOK, gin.H{"messages": "products sent successfully!", "products": products})

}
