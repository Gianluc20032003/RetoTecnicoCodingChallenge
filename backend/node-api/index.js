const express = require('express');

const app = express();
// Aumentamos el límite para permitir matrices grandes
app.use(express.json({ limit: '50mb' }));

// Helper para aplanar una matriz 2D
const flattenMatrix = (matrix) => {
    if (!Array.isArray(matrix)) return [];
    return matrix.reduce((acc, row) => acc.concat(row), []);
};

// Helper para determinar si una matriz es diagonal
// (los elementos fuera de la diagonal principal son cero o muy cercanos a cero)
const isDiagonal = (matrix) => {
    if (!matrix || matrix.length === 0) return false;
    
    const rows = matrix.length;
    const cols = matrix[0].length;
    
    // Una matriz diagonal debe ser cuadrada
    if (rows !== cols) return false;

    // Tolerancia para errores de precisión de punto flotante
    const epsilon = 1e-9;

    for (let i = 0; i < rows; i++) {
        for (let j = 0; j < cols; j++) {
            if (i !== j && Math.abs(matrix[i][j]) > epsilon) {
                return false;
            }
        }
    }
    return true;
};

app.post('/stats', (req, res) => {
    try {
        const { Q, R } = req.body;

        if (!Q || !R) {
            return res.status(400).json({ error: 'Se requieren las matrices Q y R' });
        }

        // Juntamos todos los elementos para calcular estadísticas globales
        const valuesQ = flattenMatrix(Q);
        const valuesR = flattenMatrix(R);
        const allValues = [...valuesQ, ...valuesR];

        if (allValues.length === 0) {
            return res.status(400).json({ error: 'Las matrices están vacías' });
        }

        let max = -Infinity;
        let min = Infinity;
        let sum = 0;

        for (const val of allValues) {
            if (val > max) max = val;
            if (val < min) min = val;
            sum += val;
        }

        const average = sum / allValues.length;

        // Comprobamos si Q o R son diagonales
        const q_is_diagonal = isDiagonal(Q);
        const r_is_diagonal = isDiagonal(R);
        
        // El requerimiento pide saber "Si alguna matriz es diagonal"
        const any_diagonal = q_is_diagonal || r_is_diagonal;

        // Retornamos los cálculos
        res.json({
            max,
            min,
            sum,
            average,
            q_is_diagonal,
            r_is_diagonal,
            any_diagonal
        });

    } catch (error) {
        console.error("Error al procesar estadísticas:", error);
        res.status(500).json({ error: 'Error interno en la API Node.js' });
    }
});

const PORT = process.env.PORT || 3000;
app.listen(PORT, () => {
    console.log(`API Node.js escuchando en el puerto ${PORT}`);
});
