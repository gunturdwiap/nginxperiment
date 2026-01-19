package main

import (
	"fmt"
	"net/http"
	"os"
)

var appName = os.Getenv("APP_NAME")

func main() {
	fs := http.FileServer(http.Dir("./images"))

	http.Handle("/img/", http.StripPrefix("/img", fs))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("req recieved by ", appName)

		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		http.ServeFile(w, r, "index.html")
	})

	if appName == "" {
		appName = "Server"
	}

	fmt.Println(appName, "runnin on port 8080")
	http.ListenAndServe(":8080", nil)
}
