FROM golang:1.17

# Set the working directory inside the container
WORKDIR /app

# Copy the entire project source code into the container
COPY . .

# Build the application
RUN go build -o stflip main.go

# Expose the required port for the application
EXPOSE 8080

# Run the application
CMD ["./stflip"]
