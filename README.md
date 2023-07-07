## ASCII Art Web Dockerize

The program allows users to draw ASCII Art from the input.  
Users are supposed to input only ASCII characters.  
Users are given three options of banner type i.e. Standard, Shadow, Thinkertoy.

## Run Locally

Clone the project

```bash
  git clone https://learn.zone01dakar.sn/git/frdiouf/ascii-art-web-dockerize.git
```

Go to the project directory

```bash
  cd ascii-art-web-dockerize
```

**Examples how to run the program:**

_make sure you are in project directory_

***Run locally:***

```bash
go run main.go or go run .
```
***Run using Docker:***

```bash
$ ./run.sh
```
***or***
```bash
$ docker image build -f Dockerfile -t ascii-art-web-docker .
$ docker container run -p 8080:8080 --detach --name ascii-art-web ascii-art-web-docker
```


1. Open http://localhost:8080/ in a browser
2. Type any text in english layout
3. Choose the preferred banner
4. Click the "Submit" button and see the result!

## Author

- FRANCOIS PAPE DIOUF - frdiouf
- STEPHANE BADIANE - sbadiane
- ABDOURAHMANE BALDE - abdbalde
