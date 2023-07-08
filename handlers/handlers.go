package handlers

import (
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strconv"
	"text/template"
	"time"
	"webart/dpkg"
)

type Ascii struct {
	Art      string
	Filename string
}

type err struct {
	ErrorNumber      int
	ErrorData        string
	ErrorDescription string
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		ErrorHandler(404, w, r)
		return
	}
	tmpl, err := template.ParseFiles("./templates/index.html")
	if err != nil {
		ErrorHandler(404, w, r)
		return
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
}

func CreateAsciiHandler(w http.ResponseWriter, r *http.Request) {
	// Check if it's a POST request
	if r.Method != http.MethodPost {
		ErrorHandler(405, w, r)
		return
	}

	// Retrieve the form data
	text := r.FormValue("input")
	banner := r.FormValue("banner")

	if text == "" || banner == "" {
		ErrorHandler(400, w, r)
		return
	}

	// Generate the ASCII art
	asciiArt, err := dpkg.AsciiGenerator(text, banner)
	if err != nil {
		ErrorHandler(404, w, r)
		return
	}
	if asciiArt == "" {
		ErrorHandler(400, w, r)
		return
	}

	fname := fmt.Sprintf("result-%s.txt", time.Now().Format("2006-01-02 15:04:05"))

	err = ioutil.WriteFile(fname, []byte(asciiArt), 0644)
	if err != nil {
		log.Println(err)
	}

	output := Ascii{Art: asciiArt, Filename: fname}

	tmpl, err := template.ParseFiles("templates/result.html")
	if err != nil {
		ErrorHandler(404, w, r)
		return
	}

	err = tmpl.Execute(w, output)
	if err != nil {
		fmt.Println(err)
		ErrorHandler(500, w, r)
	}
}

func DownloadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		ErrorHandler(405, w, r)
		return
	}
	fname := r.URL.Query().Get("file")

	content, err := ioutil.ReadFile(fname)
	if err != nil {
		ErrorHandler(500, w, r)
	}

	file, err := os.Open(fname)
	if err != nil {
		ErrorHandler(500, w, r)
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Content-Length", strconv.Itoa(len(content)))
	w.Header().Set("Content-Disposition", "attachment; filename=fname")

	_, err = io.Copy(w, file)

	if err != nil {
		ErrorHandler(500, w, r)
	}
}

func ValidInput(s string) bool {
	for _, r := range s {
		if r != 10 && (r < 32 || r > 126) {
			return false
		}
	}
	return true
}

func ErrorHandler(num int, w http.ResponseWriter, r *http.Request) {

	var text, description string

	switch num {
	case 405:
		text = "Bad Method"
		description = "The requested method is not allowed for this resource."
	case 400:
		text = "Bad Request."
		description = "Please check the informations you entered"
	case 404:
		text = "Not Found."
		description = "The page you are looking for cannot be found."
	case 500:
		text = "Internal Server Error."
		description = "Something unexpected happened on the server."
	}

	t, e := template.ParseFiles("./templates/error.html")

	if e != nil {
		http.Error(w, "Internal Server Error", 500)
		return
	}
	w.WriteHeader(num)
	t.Execute(w, err{ErrorNumber: num, ErrorData: text, ErrorDescription: description})
}
