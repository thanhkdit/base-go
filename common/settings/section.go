package settings

import "time"

type Config struct {
	Server      ServerSettings
	Mysql       MySqlSettings
	Clickhouse  ClickhouseSettings
	Redis       RedisSetting
	Smtp        SmtpSettings
	S3          S3Settings
	Mautic      MauticSettings
	DinosUrl    string
	AIApiKey    string
	AIUrl       string
	AIModel     string
	MaxToken    int
	Temperature float32
}

type ServerSettings struct {
	Env                          string
	Port                         string
	Mode                         string
	GinMode                      string
	ScaleoApiUrl                 string
	FirebasePrivateKeysDirectory string
}

type RedisSetting struct {
	Host        string
	Port        int
	Password    string
	Database    int
	PoolSize    int
	MaxIdle     int
	MaxActive   int
	IdleTimeout *time.Duration
}

type MySqlSettings struct {
	Host            string
	Port            int
	Username        string
	Password        string
	Dbname          string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime time.Duration
}

type ClickhouseSettings struct {
	Database        string
	DatabaseModules string
	DatabaseTest    string
	Version         string
	Host            string
	Port            string
	Name            string
	User            string
	Password        string
}

type SmtpSettings struct {
	Host         string
	Port         int
	User         string
	Password     string
	MailFrom     string
	MailUserName string
}

type S3Settings struct {
	AwsAccessKeyID     string
	AwsSecretAccessKey string
	AwsRegion          string
	AwsS3Bucket        string
}

type MauticSettings struct {
	Url      string
	Username string
	Password string
}
