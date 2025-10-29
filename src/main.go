package main

import (
	"log"

	"myapp/repos"

	"github.com/gorilla/mux"
	"xorm.io/xorm"
)

var engine *xorm.Engine

func main() {

	// Initialize database first
	if err := repos.InitDB(); err != nil {
		log.Fatal(err)
	}
	defer engine.Close()

	r := mux.NewRouter()
	RegisterRoutesAndStartServer(r)
}
