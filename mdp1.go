package main

import (
	"fmt"
	"golang.org/x/crypto/argon2"
	"log"
	)

func genkey(masterpassword string, salt []byte) []byte {
	var time uint32 = 1
	var memory uint32 = 64 * 1024
	var threads uint8 = 4
	var keyLen uint32 = 32
	
	key := argon2.IDKey([]byte(masterpassword), salt, time, memory, threads, keyLen)
	
	return key
}

func main() {
	
	password := "Password777"
	const min int = 7
	if len(password) < min {
		log.Fatal("The password must contain at least 7 characters.")
	}
	salt := []byte("Salt_here")
	if salt == nil || len(salt) == 0 {
		panic("Error : Salt expected.")
	}
	
	key := genkey(password, salt)
	
	fmt.Printf("Your AES-256 key :%x\n", key)
}
