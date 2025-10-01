import { useState } from 'react'
import axios from 'axios'
import './App.css'

function App() {
  const [namespace, setNamespace] = useState('')
  const [outputDir, setOutputDir] = useState('./output')
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState(null)
  const [error, setError] = useState(null)

  const handleDiscover = async () => {
    setLoading(true)
    setError(null)
    setResult(null)

    try {
      const response = await axios.post('/api/discover', {
        namespace: namespace || undefined,
        outputDir
      })
      setResult(response.data)
    } catch (err) {
      setError(err.response?.data?.message || err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="container">
      <header>
        <h1>🎯 ArgoCD Resource Importer</h1>
        <p>Discover and import unmanaged Kubernetes resources</p>
      </header>

      <div className="card">
        <h2>Discovery Settings</h2>

        <div className="form-group">
          <label htmlFor="namespace">
            Namespace (leave empty for all namespaces)
          </label>
          <input
            id="namespace"
            type="text"
            placeholder="default"
            value={namespace}
            onChange={(e) => setNamespace(e.target.value)}
            disabled={loading}
          />
        </div>

        <div className="form-group">
          <label htmlFor="outputDir">
            Output Directory
          </label>
          <input
            id="outputDir"
            type="text"
            value={outputDir}
            onChange={(e) => setOutputDir(e.target.value)}
            disabled={loading}
          />
        </div>

        <button
          onClick={handleDiscover}
          disabled={loading}
          className="btn-primary"
        >
          {loading ? '🔄 Discovering...' : '🔍 Discover Resources'}
        </button>
      </div>

      {result && (
        <div className="card success">
          <h3>✅ {result.message}</h3>
          {result.errors && result.errors.length > 0 && (
            <div className="warnings">
              <h4>Warnings:</h4>
              <ul>
                {result.errors.map((err, idx) => (
                  <li key={idx}>{err}</li>
                ))}
              </ul>
            </div>
          )}
        </div>
      )}

      {error && (
        <div className="card error">
          <h3>❌ Error</h3>
          <p>{error}</p>
        </div>
      )}

      <div className="info-card">
        <h3>ℹ️ How it works</h3>
        <ol>
          <li>Scans your Kubernetes cluster for resources not managed by ArgoCD</li>
          <li>Generates Helm charts using Helmify</li>
          <li>Creates ArgoCD Application manifests</li>
          <li>Saves everything to the output directory</li>
        </ol>
      </div>
    </div>
  )
}

export default App
