package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

// QRRequest define el payload esperado del cliente
type QRRequest struct {
	Matrix [][]float64 `json:"matrix"`
}

// NodeRequest define el payload a enviar a Node.js
type NodeRequest struct {
	Q [][]float64 `json:"Q"`
	R [][]float64 `json:"R"`
}

// QRResponse define la respuesta final enviada al cliente
type QRResponse struct {
	Q         [][]float64            `json:"Q"`
	R         [][]float64            `json:"R"`
	NodeStats map[string]interface{} `json:"node_stats"`
}

func main() {
	// Inicializamos la app Fiber
	app := fiber.New()
	app.Use(logger.New()) // Middleware para logs HTTP
	
	// Habilitamos CORS para que el frontend pueda hacer peticiones
	app.Use(cors.New())

	// Endpoint para recibir la matriz
	app.Post("/qr", handleQR)

	// Obtenemos el puerto de entorno o usamos 8080 por defecto
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Iniciando API Go en el puerto %s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}

// handleQR procesa la solicitud, hace factorización QR y llama a Node.js
func handleQR(c *fiber.Ctx) error {
	var req QRRequest

	// Parseamos el JSON
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Body inválido. Se espera { \"matrix\": [[...], [...]] }",
		})
	}

	// Validamos que la matriz no esté vacía
	if len(req.Matrix) == 0 || len(req.Matrix[0]) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "La matriz no puede estar vacía",
		})
	}

	// 1. Ejecutamos la factorización QR (usando Gram-Schmidt)
	q, r, err := performQR(req.Matrix)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Fallo la factorización QR: %v", err),
		})
	}

	// 2. Enviamos las matrices Q y R a Node.js
	nodeStats, err := fetchNodeStats(q, r)
	if err != nil {
		// En caso de fallo de Node.js, aún devolvemos Q y R con un aviso
		log.Printf("No se pudieron obtener estadísticas de Node.js: %v", err)
		return c.Status(fiber.StatusPartialContent).JSON(fiber.Map{
			"warning": "Fallo la comunicación con la API Node.js",
			"details": err.Error(),
			"Q":       q,
			"R":       r,
		})
	}

	// 3. Devolvemos todo junto al cliente
	return c.JSON(QRResponse{
		Q:         q,
		R:         r,
		NodeStats: nodeStats,
	})
}

// performQR realiza la factorización QR usando el proceso de Gram-Schmidt modificado
func performQR(matrix [][]float64) ([][]float64, [][]float64, error) {
	m := len(matrix)
	n := len(matrix[0])

	// Validamos que las filas tengan la misma longitud
	for _, row := range matrix {
		if len(row) != n {
			return nil, nil, fmt.Errorf("la matriz no es rectangular válida")
		}
	}

	// Inicializamos Q (m x n) y R (n x n)
	Q := make([][]float64, m)
	for i := range Q {
		Q[i] = make([]float64, n)
	}

	R := make([][]float64, n)
	for i := range R {
		R[i] = make([]float64, n)
	}

	// Extraemos columnas de la matriz original como vectores (v_i)
	v := make([][]float64, n)
	for j := 0; j < n; j++ {
		v[j] = make([]float64, m)
		for i := 0; i < m; i++ {
			v[j][i] = matrix[i][j]
		}
	}

	u := make([][]float64, n)
	e := make([][]float64, n)

	// Proceso de Gram-Schmidt
	for i := 0; i < n; i++ {
		u[i] = make([]float64, m)
		copy(u[i], v[i])

		for j := 0; j < i; j++ {
			// R[j][i] es el producto punto de e_j y v_i
			dot := dotProduct(e[j], v[i])
			R[j][i] = dot

			// Restamos la proyección: u_i = u_i - R[j][i] * e_j
			for k := 0; k < m; k++ {
				u[i][k] -= dot * e[j][k]
			}
		}

		// R[i][i] es la norma de u_i
		norm := vectorNorm(u[i])
		R[i][i] = norm

		e[i] = make([]float64, m)
		if norm > 1e-10 {
			// Normalizamos u_i para obtener e_i
			for k := 0; k < m; k++ {
				e[i][k] = u[i][k] / norm
			}
		}
	}

	// Pasamos los vectores base (e) a las columnas de Q
	for j := 0; j < n; j++ {
		for i := 0; i < m; i++ {
			Q[i][j] = e[j][i] // Redondeo simple al guardar si fuera necesario
		}
	}

	return Q, R, nil
}

// dotProduct calcula el producto escalar de dos vectores
func dotProduct(a, b []float64) float64 {
	sum := 0.0
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

// vectorNorm calcula la norma L2 (magnitud) de un vector
func vectorNorm(v []float64) float64 {
	sum := 0.0
	for _, val := range v {
		sum += val * val
	}
	return math.Sqrt(sum)
}

// fetchNodeStats envía Q y R a la API Node.js y obtiene los cálculos
func fetchNodeStats(q, r [][]float64) (map[string]interface{}, error) {
	// Definimos la URL de Node.js, puede venir de variables de entorno (útil para Docker)
	nodeURL := os.Getenv("NODE_API_URL")
	if nodeURL == "" {
		// Por defecto usaremos localhost, pero en Docker será http://node-api:3000
		nodeURL = "http://localhost:3000/stats"
	}

	reqBody := NodeRequest{
		Q: q,
		R: r,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("error al serializar petición a Node: %w", err)
	}

	resp, err := http.Post(nodeURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("error HTTP en la petición: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("la API Node devolvió status HTTP: %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("error al decodificar la respuesta JSON de Node: %w", err)
	}

	return result, nil
}
