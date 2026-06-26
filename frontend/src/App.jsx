import { useState } from 'react';
import './index.css';

function App() {
  const [matrixText, setMatrixText] = useState("12, -51, 4\n6, 167, -68\n-4, 24, -41");
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState(null);
  const [results, setResults] = useState(null);

  const parseMatrix = (text) => {
    const lines = text.trim().split('\n');
    const matrix = [];
    for (let i = 0; i < lines.length; i++) {
      const line = lines[i].trim();
      if (!line) continue;
      const row = line.split(/[,\s]+/).map(val => {
        const num = parseFloat(val);
        if (isNaN(num)) throw new Error(`Valor inválido en la fila ${i + 1}: '${val}'`);
        return num;
      });
      matrix.push(row);
    }

    if (matrix.length === 0) throw new Error("La matriz no puede estar vacía.");

    const cols = matrix[0].length;
    for (let i = 1; i < matrix.length; i++) {
      if (matrix[i].length !== cols) {
        throw new Error("Todas las filas deben tener la misma cantidad de columnas.");
      }
    }
    return matrix;
  };

  const formatMatrix = (matrix) => {
    if (!matrix) return 'N/A';
    return matrix.map(row =>
      row.map(val => {
        let num = Math.abs(val) < 1e-10 ? 0 : val;
        let str = num.toFixed(4);
        return str.padStart(9, ' ');
      }).join('  ')
    ).join('\n');
  };

  const handleCalculate = async () => {
    setError(null);
    setResults(null);
    let matrix;

    try {
      matrix = parseMatrix(matrixText);
    } catch (err) {
      setError(err.message);
      return;
    }

    setIsLoading(true);

    try {
      const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
      const response = await fetch(`${apiUrl}/qr`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        },
        body: JSON.stringify({ matrix })
      });

      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || data.warning || 'Error en la petición al servidor.');
      }

      setResults(data);
    } catch (err) {
      setError(`Error de red o de servidor: ${err.message}`);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <>
      <div className="background-blobs">
        <div className="blob blob-1"></div>
        <div className="blob blob-2"></div>
      </div>

      <main className="container">
        <header>
          <h1>Factorización <span>QR</span></h1>
        </header>

        <section className="card glass">
          <h2>Ingresar Matriz</h2>
          <p className="subtitle">Ingresa los valores separados por comas (cada línea es una fila)</p>
          <textarea
            rows="5"
            value={matrixText}
            onChange={(e) => setMatrixText(e.target.value)}
            placeholder="12, -51, 4&#10;6, 167, -68&#10;-4, 24, -41"
          ></textarea>

          <button
            className="btn-primary"
            onClick={handleCalculate}
            disabled={isLoading}
          >
            <span className="btn-text">
              {isLoading ? 'Procesando...' : 'Calcular Factorización'}
            </span>
            {isLoading && <span className="loader"></span>}
          </button>

          {error && (
            <div className="error-box">{error}</div>
          )}
        </section>

        {results && (
          <section className="results-grid">
            <div className="card glass">
              <h3>Matriz Q <span className="badge go-badge">Go API</span></h3>
              <div className="matrix-display">
                {formatMatrix(results.Q)}
              </div>
            </div>
            <div className="card glass">
              <h3>Matriz R <span className="badge go-badge">Go API</span></h3>
              <div className="matrix-display">
                {formatMatrix(results.R)}
              </div>
            </div>

            <div className="card glass stats-card span-2">
              <h3>Estadísticas <span className="badge node-badge">Node.js API</span></h3>

              {results.node_stats ? (
                <div className="stats-grid">
                  <div className="stat-item">
                    <div className="stat-label">Valor Máximo</div>
                    <div className="stat-value">{results.node_stats.max?.toFixed(4)}</div>
                  </div>
                  <div className="stat-item">
                    <div className="stat-label">Valor Mínimo</div>
                    <div className="stat-value">{results.node_stats.min?.toFixed(4)}</div>
                  </div>
                  <div className="stat-item">
                    <div className="stat-label">Suma Total</div>
                    <div className="stat-value">{results.node_stats.sum?.toFixed(4)}</div>
                  </div>
                  <div className="stat-item">
                    <div className="stat-label">Promedio</div>
                    <div className="stat-value">{results.node_stats.average?.toFixed(4)}</div>
                  </div>
                  <div className="stat-item">
                    <div className="stat-label">¿Alguna es Diagonal?</div>
                    <div className={`stat-value ${results.node_stats.any_diagonal ? 'true' : 'false'}`}>
                      {results.node_stats.any_diagonal ? 'Sí' : 'No'}
                    </div>
                  </div>
                </div>
              ) : (
                <p style={{ color: 'var(--text-muted)' }}>No se recibieron estadísticas de Node.js</p>
              )}
            </div>
          </section>
        )}
      </main>
    </>
  );
}

export default App;
