import { useEffect, useState } from 'react'

type Invoice = {
  id: string; invoice_number: string; vendor_name: string
  total_amount_including_tax: number; currency: string
  status: string; due_date: string; received_at: string
}

const statusConfig: Record<string, { label: string; bg: string; color: string }> = {
  received: { label: '受領済', bg: '#f3f4f6', color: '#374151' },
  journal_reviewing: { label: '仕訳確認中', bg: '#fef3c7', color: '#92400e' },
  pending_approval: { label: '承認待ち', bg: '#dbeafe', color: '#1e40af' },
  approved: { label: '承認済', bg: '#dcfce7', color: '#166534' },
  paid: { label: '支払済', bg: '#f3f4f6', color: '#6b7280' },
  rejected: { label: '差し戻し', bg: '#fee2e2', color: '#991b1b' },
}

const allStatuses = ['', 'received', 'journal_reviewing', 'pending_approval', 'approved', 'rejected', 'paid']

export function InvoiceList({ api, onSelect }: { api: string; onSelect: (id: string) => void }) {
  const [invoices, setInvoices] = useState<Invoice[]>([])
  const [loading, setLoading] = useState(true)
  const [statusFilter, setStatusFilter] = useState('')
  const [vendorFilter, setVendorFilter] = useState('')
  const [selected, setSelected] = useState<Set<string>>(new Set())
  const [bulkMsg, setBulkMsg] = useState('')

  const load = () => {
    setLoading(true)
    setSelected(new Set())
    setBulkMsg('')
    fetch(`${api}/invoices`).then(r => r.json()).then(data => setInvoices(data || [])).catch(console.error).finally(() => setLoading(false))
  }

  useEffect(() => { load() }, [])

  const filtered = invoices.filter(inv => {
    if (statusFilter && inv.status !== statusFilter) return false
    if (vendorFilter && !inv.vendor_name.includes(vendorFilter)) return false
    return true
  })

  const vendors = [...new Set(invoices.map(inv => inv.vendor_name))]

  const toggleSelect = (id: string) => {
    const next = new Set(selected)
    if (next.has(id)) next.delete(id); else next.add(id)
    setSelected(next)
  }

  const toggleAll = () => {
    if (selected.size === filtered.length) {
      setSelected(new Set())
    } else {
      setSelected(new Set(filtered.map(inv => inv.id)))
    }
  }

  const selectedInvoices = invoices.filter(inv => selected.has(inv.id))

  const bulkAction = async (label: string, fn: (inv: Invoice) => Promise<Response>) => {
    setBulkMsg('')
    const targets = selectedInvoices
    if (targets.length === 0) { setBulkMsg('請求書を選択してください'); return }

    let success = 0, fail = 0
    for (const inv of targets) {
      try {
        const res = await fn(inv)
        if (res.ok) success++; else fail++
      } catch { fail++ }
    }
    setBulkMsg(`${label}: ${success}件成功${fail > 0 ? `、${fail}件失敗` : ''}`)
    load()
  }

  const bulkApprove = () => {
    const approverID = prompt('承認者ID')
    if (!approverID) return
    bulkAction('一括承認', (inv) =>
      fetch(`${api}/invoices/${inv.id}/approve`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ approver_id: approverID }),
      })
    )
  }

  const bulkGenerateTransfer = () => {
    const bank = prompt('銀行名', 'みずほ銀行')
    const branch = prompt('支店名', '渋谷支店')
    const accNum = prompt('口座番号', '1234567')
    const holder = prompt('口座名義', 'カ）ABC')
    const date = prompt('振込予定日', '2026-06-30')
    if (!bank || !branch || !accNum || !holder || !date) return
    bulkAction('振込データ一括生成', (inv) =>
      fetch(`${api}/transfers`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ invoice_id: inv.id, bank_name: bank, branch_name: branch, account_number: accNum, account_holder: holder, scheduled_date: date }),
      })
    )
  }

  if (loading) return <p style={{ color: 'var(--gray-500)' }}>読み込み中...</p>

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <h2 style={{ margin: 0, fontSize: 18 }}>請求書一覧</h2>
        <button onClick={load} style={{ padding: '6px 16px', border: '1px solid var(--gray-300)', borderRadius: 'var(--radius)', background: '#fff' }}>↻ 更新</button>
      </div>

      {/* 絞り込み */}
      <div style={{ display: 'flex', gap: 12, marginBottom: 12, alignItems: 'center' }}>
        <label style={{ fontSize: 13, color: 'var(--gray-500)' }}>絞り込み:</label>
        <select value={statusFilter} onChange={e => setStatusFilter(e.target.value)} style={{ padding: '6px 12px', borderRadius: 'var(--radius)', border: '1px solid var(--gray-300)', fontSize: 13 }}>
          <option value="">全てのステータス</option>
          {allStatuses.filter(s => s).map(s => (
            <option key={s} value={s}>{statusConfig[s]?.label || s}</option>
          ))}
        </select>
        <select value={vendorFilter} onChange={e => setVendorFilter(e.target.value)} style={{ padding: '6px 12px', borderRadius: 'var(--radius)', border: '1px solid var(--gray-300)', fontSize: 13 }}>
          <option value="">全ての取引先</option>
          {vendors.map(v => (
            <option key={v} value={v}>{v}</option>
          ))}
        </select>
        {(statusFilter || vendorFilter) && (
          <button onClick={() => { setStatusFilter(''); setVendorFilter('') }} style={{ padding: '4px 12px', border: '1px solid var(--gray-300)', borderRadius: 'var(--radius)', background: '#fff', fontSize: 12, cursor: 'pointer' }}>✕ クリア</button>
        )}
        <span style={{ fontSize: 12, color: 'var(--gray-400)', marginLeft: 'auto' }}>{filtered.length}件</span>
      </div>

      {/* 一括操作 */}
      {selected.size > 0 && (
        <div style={{ display: 'flex', gap: 8, alignItems: 'center', marginBottom: 12, padding: '10px 16px', background: 'var(--primary-light)', borderRadius: 'var(--radius)', border: '1px solid #bfdbfe' }}>
          <span style={{ fontSize: 13, fontWeight: 600, color: 'var(--primary)' }}>{selected.size}件選択中</span>
          <button onClick={bulkApprove} style={{ padding: '4px 14px', border: '1px solid var(--success)', borderRadius: 'var(--radius)', background: '#fff', color: 'var(--success)', fontSize: 12, fontWeight: 600, cursor: 'pointer' }}>一括承認</button>
          <button onClick={bulkGenerateTransfer} style={{ padding: '4px 14px', border: '1px solid var(--gray-700)', borderRadius: 'var(--radius)', background: '#fff', color: 'var(--gray-700)', fontSize: 12, fontWeight: 600, cursor: 'pointer' }}>振込データ一括生成</button>
          <button onClick={() => setSelected(new Set())} style={{ padding: '4px 14px', border: '1px solid var(--gray-300)', borderRadius: 'var(--radius)', background: '#fff', fontSize: 12, cursor: 'pointer' }}>選択解除</button>
        </div>
      )}

      {bulkMsg && <p style={{ padding: 10, background: bulkMsg.includes('失敗') ? '#fee2e2' : '#dcfce7', borderRadius: 'var(--radius)', fontSize: 13, marginBottom: 12 }}>{bulkMsg}</p>}

      <div style={{ background: '#fff', borderRadius: 'var(--radius)', boxShadow: 'var(--shadow)', overflow: 'hidden' }}>
        <table>
          <thead><tr style={{ borderBottom: '2px solid var(--gray-200)' }}>
            <th style={{ width: 40 }}>
              <input type="checkbox" checked={selected.size === filtered.length && filtered.length > 0} onChange={toggleAll} />
            </th>
            <th>請求書番号</th><th>取引先</th><th>金額(税込)</th><th>ステータス</th><th>支払期日</th><th>受領日</th>
          </tr></thead>
          <tbody>
            {filtered.map(inv => {
              const s = statusConfig[inv.status] || { label: inv.status, bg: '#f3f4f6', color: '#333' }
              return (
                <tr key={inv.id} style={{ cursor: 'pointer' }}>
                  <td onClick={e => e.stopPropagation()}>
                    <input type="checkbox" checked={selected.has(inv.id)} onChange={() => toggleSelect(inv.id)} />
                  </td>
                  <td onClick={() => onSelect(inv.id)} style={{ fontWeight: 600 }}>{inv.invoice_number}</td>
                  <td onClick={() => onSelect(inv.id)}>{inv.vendor_name}</td>
                  <td onClick={() => onSelect(inv.id)} style={{ fontFamily: 'monospace' }}>¥{inv.total_amount_including_tax.toLocaleString()}</td>
                  <td onClick={() => onSelect(inv.id)}><span style={{ display: 'inline-block', padding: '2px 10px', borderRadius: 12, fontSize: 12, fontWeight: 600, background: s.bg, color: s.color }}>{s.label}</span></td>
                  <td onClick={() => onSelect(inv.id)}>{inv.due_date}</td>
                  <td onClick={() => onSelect(inv.id)}>{inv.received_at}</td>
                </tr>
              )
            })}
            {filtered.length === 0 && <tr><td colSpan={7} style={{ textAlign: 'center', color: 'var(--gray-500)', padding: 32 }}>該当する請求書がありません</td></tr>}
          </tbody>
        </table>
      </div>
    </div>
  )
}
