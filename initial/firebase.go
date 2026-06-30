package initial

import (
	"context"
	firebase "firebase.google.com/go"
	"go-base-api/app/configs"
	"go-base-api/global"
	"google.golang.org/api/option"
	"log"
)

// InitFirebase initializes Firebase Admin SDK
func InitFirebase() {
	ctx := context.Background()

	opt := option.WithCredentialsFile(configs.FirebasePrivateKeysDirectory)

	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		log.Fatalf("error initializing Firebase Admin SDK: %v", err)
	}

	firestoreClient, err := app.Firestore(ctx)
	if err != nil {
		log.Fatalf("error initializing Firestore: %v", err)
	}

	global.FirebaseApp = app
	global.FirestoreClient = firestoreClient
}
