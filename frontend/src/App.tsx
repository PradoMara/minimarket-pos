import { useEffect, useState } from 'react';
import './App.css';
import { GuardarNota, LeerNota } from "../wailsjs/go/main/App";

function App() {
    const [guardado, setGuardado] = useState<string>("Cargando...");
    const [texto, setTexto] = useState<string>('');
    const [error, setError] = useState<string>('');

    useEffect(() => {
        LeerNota()
            .then((res) => setGuardado(res || "(sin registro aún)"))
            .catch((err) => setError(String(err)));
    }, []);

    function guardar() {
        setError('');
        GuardarNota(texto)
            .then((res) => setGuardado(res))
            .catch((err) => setError(String(err)));
    }

    return (
        <div id="App" style={{ padding: 24 }}>
            <h2>Prueba de humo: Wails + React + SQLite</h2>
            <p id="result" className="result">
                Último registro en SQLite: <strong>{guardado}</strong>
            </p>
            {error && <p style={{ color: '#ff6b6b' }}>Error: {error}</p>}
            <div id="input" className="input-box">
                <input
                    id="nota"
                    className="input"
                    value={texto}
                    onChange={(e) => setTexto(e.target.value)}
                    placeholder="Escribe un texto para guardar en SQLite"
                    autoComplete="off"
                    type="text"
                />
                <button className="btn" onClick={guardar}>Guardar en SQLite</button>
            </div>
        </div>
    );
}

export default App;
