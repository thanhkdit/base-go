package configs

import (
	"log"
	"os"
)

var FirebasePrivateKeysDirectory string

func init() {
	FirebasePrivateKeysDirectory = os.Getenv("FIREBASE_PRIVATE_KEYS_DIRECTORY")
	if FirebasePrivateKeysDirectory == "" {
		log.Fatal("FIREBASE_PRIVATE_KEYS_DIRECTORY is not set")
	}
}
