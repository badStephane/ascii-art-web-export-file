# Use a base image
FROM golang:1.20-alpine

# Set the working directory inside the container
WORKDIR /app

# Copy the necessary files from the host to the container
COPY . /app

RUN apk add --no-cache bash

# Build the Go application
RUN go build -o server


# Expose a port for the Go application
EXPOSE 8080

# Set metadata labels
LABEL version="1.0" \
      authors="frdiouf; sbadiane; abdbalde" \
      description="Ascii Art Web Dockerize"

# Set the command to run when the container starts
CMD ["./server"]