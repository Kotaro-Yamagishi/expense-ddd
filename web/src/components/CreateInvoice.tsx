import { useState } from 'react'

type Line = { description: string; tax_rate: number; amount_excluding_tax: number; tax_amount: number; currency: string }

export function CreateInvoice({ api, onCreated }: { api: string; onCreated: () => void }) {
  const [form, setForm] = useState({
    uploaded_by: 'user-001',
    vendor_name: '',
    invoice_number: '',
    due_date: '',
    registration_number: '',
  })
  const [lines, setLines] = useState<Line[]>([{ description: '', tax_rate: 10, amount_excluding_tax: 0, tax_amount: 0, currency: 'JPY' }])
  const [msg, setMsg] = useState('')

  const addLine = () => setLines([...lines, { description: '', tax_rate: 10, amount_excluding_tax: 0, tax_amount: 0, currency: 'JPY' }])

  const updateLine = (i: number, field: string, value: string | number) => {
    const updated = [...lines]
    ;(updated[i] as any)[field] = value
    // 消費税を自動計算
    if (field === 'amount_excluding_tax' || field === 'tax_rate') {
      updated[i].tax_amount = Math.floor(Number(updated[i].amount_excluding_tax) * Number(updated[i].tax_rate) / 100)
    }
    setLines(updated)
  }

  const submit = async () => {
    setMsg('')
    const body = {
      ...form,
      registration_number: form.registration_number || null,
      lines: lines.map(l => ({ ...l, amount_excluding_tax: Number(l.amount_excluding_tax), tax_amount: Number(l.tax_amount) })),
    }
    try {
      const res = await fetch(`${api}/invoices`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
      const data = await res.json()
      if (!res.ok) { setMsg(`エラー: ${data.error}`); return }
      setMsg(`作成成功: ${data.invoice_id}`)
      setTimeout(onCreated, 1000)
    } catch (e: any) { setMsg(`エラー: ${e.message}`) }
  }

  return (
    <div>
      <h2>請求書登録</h2>
      {msg && <p style={{ padding: 8, background: msg.startsWith('エラー') ? '#fee' : '#efe', borderRadius: 4 }}>{msg}</p>}

      <div style={{ display: 'grid', gridTemplateColumns: '140px 1fr', gap: 8, marginBottom: 20, maxWidth: 500 }}>
        <label>アップロード者</label><input value={form.uploaded_by} onChange={e => setForm({ ...form, uploaded_by: e.target.value })} />
        <label>取引先名</label><input value={form.vendor_name} onChange={e => setForm({ ...form, vendor_name: e.target.value })} placeholder="株式会社ABC" />
        <label>請求書番号</label><input value={form.invoice_number} onChange={e => setForm({ ...form, invoice_number: e.target.value })} placeholder="INV-001" />
        <label>支払期日</label><input type="date" value={form.due_date} onChange={e => setForm({ ...form, due_date: e.target.value })} />
        <label>登録番号</label><input value={form.registration_number} onChange={e => setForm({ ...form, registration_number: e.target.value })} placeholder="T1234567890123（空欄=非適格）" />
      </div>

      <h3>明細</h3>
      <table style={{ borderCollapse: 'collapse', marginBottom: 10 }}>
        <thead><tr>
          <th style={th}>品目</th><th style={th}>税率(%)</th><th style={th}>税抜金額</th><th style={th}>消費税</th>
        </tr></thead>
        <tbody>
          {lines.map((l, i) => (
            <tr key={i}>
              <td style={td}><input value={l.description} onChange={e => updateLine(i, 'description', e.target.value)} placeholder="サーバー保守費" /></td>
              <td style={td}><input type="number" value={l.tax_rate} onChange={e => updateLine(i, 'tax_rate', Number(e.target.value))} style={{ width: 60 }} /></td>
              <td style={td}><input type="number" value={l.amount_excluding_tax} onChange={e => updateLine(i, 'amount_excluding_tax', Number(e.target.value))} style={{ width: 100 }} /></td>
              <td style={td}>{l.tax_amount.toLocaleString()}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <button onClick={addLine} style={{ marginBottom: 20 }}>+ 明細追加</button>

      <div>
        <button onClick={submit} style={{ padding: '10px 24px', background: '#0066cc', color: '#fff', border: 'none', borderRadius: 4, cursor: 'pointer', fontSize: 16 }}>
          請求書を登録
        </button>
      </div>
    </div>
  )
}

const th: React.CSSProperties = { padding: '6px 10px', textAlign: 'left' }
const td: React.CSSProperties = { padding: '4px 6px' }
