package global

import (
	"cloud.google.com/go/firestore"
	"database/sql"
	firebase "firebase.google.com/go"
	"go-base-api/common/settings"
	"gorm.io/gorm"
)

var (
	Config      settings.Config
	DB          *gorm.DB
	Clickhouse  *sql.DB
	FirebaseApp *firebase.App
	FirestoreClient *firestore.Client
)
