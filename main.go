package main
import (
	"fmt"
	"crypto/sha256" // importuje paket koji koristi SHA-256 algoritam
)

func main() {
	data := "Hello, World!"
	hash := sha256.Sum256([]byte(data)) // potrebno je konvertovati string u niz bajtova
	fmt.Printf("SHA-256 Hash: %x\n", hash)
}