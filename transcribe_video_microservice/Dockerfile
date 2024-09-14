FROM golang:1

# Set working directory in container
WORKDIR /usr/src/app

# Copy go.mod and go.sum files
COPY go.mod ./
COPY go.sum ./

# Install dependencies
RUN go mod download

# Copy the rest of the application code
COPY . .

# Start the application
CMD ["go", "run", "main.go"]
