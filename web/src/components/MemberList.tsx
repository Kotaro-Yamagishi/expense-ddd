import { useEffect, useState } from 'react'

type Member = { id: string; name: string; email: string; role: string }

const roleLabel: Record<string, string> = {
  manager: '課長',
  director: '部長',
  executive: '役員',
  member: '一般',
  viewer: '閲覧者',
}

export function MemberList({ api }: { api: string }) {
  const [members, setMembers] = useState<Member[]>([])
  const [form, setForm] = useState({ name: '', email: '', role: 'member', organization_id: '00000000-0000-7000-8000-000000000100' })
  const [msg, setMsg] = useState('')

  const load = () => { fetch(`${api}/members`).then(r => r.json()).then(data => setMembers(data || [])).catch(console.error) }
  useEffect(() => { load() }, [])

  const create = async () => {
    setMsg('')
    try {
      const res = await fetch(`${api}/members`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(form) })
      const data = await res.json()
      if (!res.ok) { setMsg(`エラー: ${data.error}`); return }
      setMsg(`作成成功`)
      setForm({ ...form, name: '', email: '' })
      load()
    } catch (e: any) { setMsg(`エラー: ${e.message}`) }
  }

  return (
    <div>
      <h2 style={{ fontSize: 18, marginBottom: 16 }}>メンバー</h2>

      <div style={{ background: '#fff', borderRadius: 'var(--radius)', boxShadow: 'var(--shadow)', overflow: 'hidden', marginBottom: 24 }}>
        <table>
          <thead><tr style={{ borderBottom: '2px solid var(--gray-200)' }}>
            <th>名前</th><th>メール</th><th>ロール</th><th>ID</th>
          </tr></thead>
          <tbody>
            {members.map(m => (
              <tr key={m.id}>
                <td style={{ fontWeight: 600 }}>{m.name}</td>
                <td>{m.email}</td>
                <td><span style={{ padding: '2px 10px', borderRadius: 12, fontSize: 12, background: 'var(--gray-100)', color: 'var(--gray-700)' }}>{roleLabel[m.role] || m.role}</span></td>
                <td style={{ fontFamily: 'monospace', fontSize: 12, color: 'var(--gray-500)', cursor: 'pointer' }} onClick={() => { navigator.clipboard.writeText(m.id); }} title="クリックでコピー">{m.id.slice(0, 8)}... 📋</td>
              </tr>
            ))}
            {members.length === 0 && <tr><td colSpan={4} style={{ textAlign: 'center', color: 'var(--gray-500)', padding: 32 }}>メンバーがいません</td></tr>}
          </tbody>
        </table>
      </div>

      <div style={{ background: '#fff', borderRadius: 'var(--radius)', boxShadow: 'var(--shadow)', padding: 24 }}>
        <h3 style={{ marginTop: 0, fontSize: 16 }}>メンバー登録</h3>
        {msg && <p style={{ padding: 10, background: msg.startsWith('エラー') ? '#fee2e2' : '#dcfce7', borderRadius: 'var(--radius)', fontSize: 13 }}>{msg}</p>}
        <div style={{ display: 'flex', gap: 10, alignItems: 'center', flexWrap: 'wrap' }}>
          <input value={form.name} onChange={e => setForm({ ...form, name: e.target.value })} placeholder="名前" style={{ width: 160 }} />
          <input value={form.email} onChange={e => setForm({ ...form, email: e.target.value })} placeholder="メールアドレス" style={{ width: 240 }} />
          <select value={form.role} onChange={e => setForm({ ...form, role: e.target.value })}>
            <option value="manager">課長</option>
            <option value="director">部長</option>
            <option value="executive">役員</option>
            <option value="member">一般</option>
            <option value="viewer">閲覧者</option>
          </select>
          <button onClick={create} style={{ padding: '8px 20px', background: 'var(--primary)', color: '#fff', border: 'none', borderRadius: 'var(--radius)', fontWeight: 600 }}>登録</button>
        </div>
      </div>
    </div>
  )
}
