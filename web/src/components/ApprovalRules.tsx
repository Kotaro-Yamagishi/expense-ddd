import { useEffect, useState } from 'react'

type Rule = {
  id: string
  tenant_id: string
  min_amount: number
  max_amount: number | null
  required_roles: string[]
}

const roleLabel: Record<string, string> = {
  manager: '課長',
  director: '部長',
  executive: '役員',
}

export function ApprovalRules({ api }: { api: string }) {
  const [rules, setRules] = useState<Rule[]>([])
  const [form, setForm] = useState({ min_amount: '0', max_amount: '', required_roles: ['manager'] as string[] })
  const [msg, setMsg] = useState('')

  const load = () => {
    fetch(`${api}/approval-rules`).then(r => r.json()).then(data => setRules(data || [])).catch(console.error)
  }

  useEffect(() => { load() }, [])

  const create = async () => {
    setMsg('')
    const body = {
      min_amount: Number(form.min_amount),
      max_amount: form.max_amount ? Number(form.max_amount) : null,
      required_roles: form.required_roles,
    }
    try {
      const res = await fetch(`${api}/approval-rules`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
      if (!res.ok) { const d = await res.json(); setMsg(`エラー: ${d.error}`); return }
      setMsg('作成成功')
      setForm({ min_amount: '0', max_amount: '', required_roles: ['manager'] })
      load()
    } catch (e: any) { setMsg(`エラー: ${e.message}`) }
  }

  const remove = async (id: string) => {
    if (!confirm('このルールを削除しますか？')) return
    await fetch(`${api}/approval-rules/${id}`, { method: 'DELETE' })
    load()
  }

  const toggleRole = (role: string) => {
    const roles = form.required_roles.includes(role)
      ? form.required_roles.filter(r => r !== role)
      : [...form.required_roles, role]
    setForm({ ...form, required_roles: roles })
  }

  const formatAmount = (n: number) => `¥${n.toLocaleString()}`

  return (
    <div>
      <h2 style={{ fontSize: 18, marginBottom: 16 }}>承認ルール設定</h2>
      <p style={{ color: 'var(--gray-500)', fontSize: 13, marginBottom: 16 }}>
        請求書の金額に応じて、承認に必要なロールを設定します。全てのロールが承認しないと承認済みになりません。
      </p>

      <div style={{ background: '#fff', borderRadius: 'var(--radius)', boxShadow: 'var(--shadow)', overflow: 'hidden', marginBottom: 24 }}>
        <table>
          <thead><tr style={{ borderBottom: '2px solid var(--gray-200)' }}>
            <th>金額範囲</th><th>必要な承認ロール</th><th></th>
          </tr></thead>
          <tbody>
            {rules.map(rule => (
              <tr key={rule.id}>
                <td style={{ fontFamily: 'monospace' }}>
                  {formatAmount(rule.min_amount)} 〜 {rule.max_amount ? formatAmount(rule.max_amount) : '上限なし'}
                </td>
                <td>
                  <div style={{ display: 'flex', gap: 4, flexWrap: 'wrap' }}>
                    {rule.required_roles.map(r => (
                      <span key={r} style={{ display: 'inline-block', padding: '2px 10px', borderRadius: 12, fontSize: 12, fontWeight: 600, background: '#dbeafe', color: '#1e40af' }}>
                        {roleLabel[r] || r}
                      </span>
                    ))}
                  </div>
                </td>
                <td>
                  <button onClick={() => remove(rule.id)} style={{ padding: '4px 12px', border: '1px solid var(--danger)', borderRadius: 'var(--radius)', background: '#fff', color: 'var(--danger)', fontSize: 12, cursor: 'pointer' }}>削除</button>
                </td>
              </tr>
            ))}
            {rules.length === 0 && <tr><td colSpan={3} style={{ textAlign: 'center', color: 'var(--gray-500)', padding: 32 }}>ルールがありません</td></tr>}
          </tbody>
        </table>
      </div>

      <div style={{ background: '#fff', borderRadius: 'var(--radius)', boxShadow: 'var(--shadow)', padding: 24 }}>
        <h3 style={{ marginTop: 0, fontSize: 16 }}>ルール追加</h3>
        {msg && <p style={{ padding: 10, background: msg.startsWith('エラー') ? '#fee2e2' : '#dcfce7', borderRadius: 'var(--radius)', fontSize: 13, marginBottom: 12 }}>{msg}</p>}

        <div style={{ display: 'flex', gap: 16, marginBottom: 16, flexWrap: 'wrap' }}>
          <div>
            <label style={{ fontSize: 12, color: 'var(--gray-500)', display: 'block', marginBottom: 4 }}>金額下限（以上）</label>
            <input type="number" value={form.min_amount} onChange={e => setForm({ ...form, min_amount: e.target.value })} style={{ width: 160 }} />
          </div>
          <div>
            <label style={{ fontSize: 12, color: 'var(--gray-500)', display: 'block', marginBottom: 4 }}>金額上限（未満）</label>
            <input type="number" value={form.max_amount} onChange={e => setForm({ ...form, max_amount: e.target.value })} placeholder="空 = 上限なし" style={{ width: 160 }} />
          </div>
        </div>

        <div style={{ marginBottom: 16 }}>
          <label style={{ fontSize: 12, color: 'var(--gray-500)', display: 'block', marginBottom: 8 }}>必要な承認ロール（全員の承認が必要）</label>
          <div style={{ display: 'flex', gap: 16 }}>
            {(['manager', 'director', 'executive'] as const).map(role => (
              <label key={role} style={{ display: 'flex', alignItems: 'center', gap: 6, cursor: 'pointer', padding: '6px 12px', border: form.required_roles.includes(role) ? '2px solid var(--primary)' : '1px solid var(--gray-300)', borderRadius: 'var(--radius)', background: form.required_roles.includes(role) ? 'var(--primary-light)' : '#fff' }}>
                <input type="checkbox" checked={form.required_roles.includes(role)} onChange={() => toggleRole(role)} style={{ display: 'none' }} />
                {roleLabel[role]}
              </label>
            ))}
          </div>
        </div>

        <button onClick={create} style={{ padding: '8px 24px', background: 'var(--primary)', color: '#fff', border: 'none', borderRadius: 'var(--radius)', fontWeight: 600, fontSize: 14 }}>ルールを追加</button>
      </div>
    </div>
  )
}
