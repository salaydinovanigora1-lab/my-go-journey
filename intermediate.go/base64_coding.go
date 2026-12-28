package main

import (
	"encoding/base64"
	"fmt"
)

func main() {

	data := []byte("Hello, Base64 Encoding")

	// Encode Base64
	encoded := base64.StdEncoding.EncodeToString(data)
	fmt.Println(encoded)

	// Decode from base64
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		fmt.Println("Error in decoding:", err)
		return
	}
	fmt.Println("Decoded:", decoded)

	// URL safe, avoid '/' and ' + '

	urlSafeEncoded := base64.URLEncoding.EncodeToString(data)
	fmt.Println("URL Safe encoded:", urlSafeEncoded)

}
