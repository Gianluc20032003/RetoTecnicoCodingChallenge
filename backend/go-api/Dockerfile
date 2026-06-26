FROM golang:1.21-alpine

WORKDIR /app

# Copiamos archivos de módulos
COPY go.mod ./

# Copiamos el resto del código
COPY . .

# Al no tener go.sum generado localmente, forzamos su generación en el contenedor
RUN go mod tidy

# Compilamos el binario de Go
RUN go build -o main .

# Exponemos el puerto de Fiber
EXPOSE 8080

# Ejecutamos el binario
CMD ["./main"]
