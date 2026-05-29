package models

type Config struct {
	ServerPort int    `json:"server_port"`
	SecretKey  string `json:"secret_key"`
	SizeLimit  string `json:"size_limit"`
}
