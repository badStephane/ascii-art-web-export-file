package handlers

import (
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
	"text/template"
	"webart/dpkg"
)

type Ascii struct {
	Input  string
	Banner string
	Art    string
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

	// Generate the ASCII art
	asciiArt, err := dpkg.AsciiGenerator(text, banner)
	if err != nil {
		if err.Error() == "Bad Request" {
			ErrorHandler(400, w, r)
			return
		}
		ErrorHandler(404, w, r)
		return
	}

	output := Ascii{Art: asciiArt, Input: text, Banner: banner}

	tmpl, err := template.ParseFiles("templates/result.html")
	if err != nil {
		ErrorHandler(404, w, r)
		return
	}

	err = tmpl.Execute(w, output)
	if err != nil {
		ErrorHandler(500, w, r)
	}
}

func Dowloader(w http.ResponseWriter, r *http.Request) {
	text := r.FormValue("input")
	banner := r.FormValue("banner")
	asciiArt, _ := dpkg.AsciiGenerator(text, banner)

	tmpFile, err := ioutil.TempFile("", "result.txt")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write([]byte(asciiArt))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fileInfo, err := tmpFile.Stat()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Content-Length", strconv.FormatInt(fileInfo.Size(), 10))
	w.Header().Set("Content-Disposition", "attachment; filename=\"result.txt\"")
	http.ServeFile(w, r, tmpFile.Name())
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

func Dowloader(w http.ResponseWriter, r *http.Request) {
	text := r.FormValue("inputinresult")
	banner := r.FormValue("bannerinresult")
	asciiArt, _ := dpkg.AsciiGenerator(text, banner)

	tmpFile, err := ioutil.TempFile("", "zone01.txt")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write([]byte(asciiArt))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fileInfo, err := tmpFile.Stat()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Content-Length", strconv.FormatInt(fileInfo.Size(), 10))
	w.Header().Set("Content-Disposition", "attachment; filename=\"zone01.txt\"")
	http.ServeFile(w, r, tmpFile.Name())
}
