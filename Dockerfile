FROM golang:1.17

# Set the working directory inside the container
WORKDIR /app

# Copy go.mod and go.sum files into the container
COPY go.mod go.sum ./

# Download all dependencies
RUN go mod download

# Copy the entire project source code into the container
COPY . .

# Build the application
RUN go build -o stflip main.go

# Expose the required port for the application
EXPOSE 8080

# Run the application
CMD ["./stflip"]
