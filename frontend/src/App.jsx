import { useState } from 'react'
import { handleGenerate, handleCheckPassword } from './Password'

function App() {
  const [form, setForm] = useState({ password: '' })

  const handleChange = (e) => {
    setForm(prev => ({ ...prev, [e.target.name]: e.target.value }))
  }

  const handleSubmit = (e) => {
    e.preventDefault()
    console.log('Submitted:', form)
  }

  return (
    <div style={styles.page}>
      <form onSubmit={handleSubmit} style={styles.form}>
        <input
          type="text"
          name="password"
          value={form.password}
          onChange={handleChange}
          placeholder="Enter text..."
          style={styles.input}
        />
        <div style={styles.buttonRow}>
          <button type="submit" style={styles.button}>Submit</button>
          <button type="button" onClick={handleGenerate} style={styles.button}>Generate</button>
          <button type="button" onClick={() => handleCheckPassword(form.password)} style={styles.button}>Check Password</button>
        </div>
      </form>
    </div>
  )
}

const styles = {
  page: {
    display: 'flex',
    justifyContent: 'center',
    alignItems: 'center',
    height: '100vh',
    margin: 0,
    backgroundColor: '#fff',
  },
  form: {
    display: 'flex',
    flexDirection: 'column',
    alignItems: 'center',
    gap: '12px',
  },
  input: {
    padding: '10px 14px',
    fontSize: '16px',
    border: '1px solid #ccc',
    borderRadius: '6px',
    width: '280px',
    outline: 'none',
  },
  buttonRow: {
    display: 'flex',
    gap: '8px',
    width: '100%',
  },
  button: {
    padding: '10px 24px',
    fontSize: '16px',
    backgroundColor: '#0070f3',
    color: '#fff',
    border: 'none',
    borderRadius: '6px',
    cursor: 'pointer',
    width: '100%',
  },
}

export default App
