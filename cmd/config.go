package main

type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string
}
