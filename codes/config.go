package main

import "os"

type Config struct {
	Address             string
	FTPAddress          string
	FTPUsername         string
	FTPPassword         string
	FTPWorkingDirectory string
}

func GetConfig() Config {
	return Config{
		Address:             ":" + os.Getenv("APP_PORT"),
		FTPAddress:          os.Getenv("SFTP_ADDR"),
		FTPUsername:         os.Getenv("SFTP_USER"),
		FTPPassword:         os.Getenv("SFTP_PASSWORD"),
		FTPWorkingDirectory: os.Getenv("SFTP_WORKDIR"),
	}
}
