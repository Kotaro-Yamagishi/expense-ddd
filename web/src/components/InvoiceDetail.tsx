import { useEffect, useState } from 'react'

type Detail = {
  id: string
  invoice_number: string
  vendor_name: string
  received_at: string
  due_date: string
  status: string
  registration_number: string | null
  is_qualified_invoice: boolean
  total_amount_excluding_tax: number
  total_tax_amount: number
  total_amount_including_tax: number
  currency: string
  required_roles?: string[]
  approvals?: { approver_id: string; role: string }[]
  line_items: { line_number: number; description: string; tax_rate: number; amount_excluding_tax: number; tax_amount: number }[]
  journal_entries?: { id: string; type: string; status: string; department: string | null; description: string; total_debit: number; total_credit: number; lines: { side: string; account_code: string; account_name: string; amount: number; tax_category: string }[] }[]
}

const statusConfig: Record<string, { label: string; bg: string; color: string }> = {
  received: { label: '受領済', bg: '#f3f4f6', color: '#374151' },
  journal_reviewing: { label: '仕訳確認中', bg: '#fef3c7', color: '#92400e' },
  pending_approval: { label: '承認待ち', bg: '#dbeafe', color: '#1e40af' },
  approved: { label: '承認済', bg: '#dcfce7', color: '#166534' },
  paid: { label: '支払済', bg: '#f3f4f6', color: '#6b7280' },
  rejected: { label: '差し戻し', bg: '#fee2e2', color: '#991b1b' },
}

export function InvoiceDetail({ api, invoiceId, onBack }: { api: string; invoiceId: string; onBack: () => void }) {
  const [detail, setDetail] = useState<Detail | null>(null)
  const [error, setError] = useState('')
  const [msg, setMsg] = useState('')
  const [activeAction, setActiveAction] = useState<string>('')
  const [approverID, setApproverID] = useState('')
  const [approverRole, setApproverRole] = useState('manager')
  const [rejectedBy, setRejectedBy] = useState('')
  const [rejectionReason, setRejectionReason] = useState('')
  const [transferForm, setTransferForm] = useState({
    bank_name: 'みずほ銀行', branch_name: '渋谷支店',
    account_number: '1234567', account_holder: 'カ）ABC',
    scheduled_date: '2026-06-30',
  })

  const load = () => {
    setError('')
    fetch(`${api}/invoices/${invoiceId}`)
      .then(r => {
        if (!r.ok) throw new Error(`HTTP ${r.status}`)
        return r.json()
      })
      .then(setDetail)
      .catch(e => setError(`読み込みエラー: ${e.message}`))
  }

  useEffect(() => { load() }, [invoiceId])

  const action = async (url: string, body?: object) => {
    setMsg('')
    try {
      const res = await fetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: body ? JSON.stringify(body) : undefined })
      const data = await res.json()
      if (!res.ok) { setMsg(`エラー: ${data.error}`); return }
      setMsg(`成功: ${JSON.stringify(data)}`)
      load()
    } catch (e: any) { setMsg(`エラー: ${e.message}`) }
  }

  if (error) return (
    <div>
      <button onClick={onBack} style={backBtn}>← 一覧に戻る</button>
      <div style={{ padding: 20, background: '#fee2e2', borderRadius: 'var(--radius)', marginTop: 16 }}>{error}</div>
    </div>
  )

  if (!detail) return <p style={{ color: 'var(--gray-500)' }}>読み込み中...</p>

  const s = statusConfig[detail.status] || { label: detail.status, bg: '#f3f4f6', color: '#333' }

  return (
    <div>
      <button onClick={onBack} style={backBtn}>← 一覧に戻る</button>

      {/* ヘッダー */}
      <div style={{ ...card, marginTop: 16 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: 16 }}>
          <div>
            <h2 style={{ margin: '0 0 4px 0', fontSize: 20 }}>{detail.invoice_number}</h2>
            <p style={{ margin: 0, fontSize: 16, color: 'var(--gray-700)' }}>{detail.vendor_name}</p>
          </div>
          <span style={{ padding: '4px 14px', borderRadius: 16, fontSize: 13, fontWeight: 600, background: s.bg, color: s.color }}>{s.label}</span>
        </div>

        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 16 }}>
          <InfoItem label="受領日" value={detail.received_at} />
          <InfoItem label="支払期日" value={detail.due_date} />
          <InfoItem label="登録番号" value={
            (detail.registration_number || '—') + (detail.is_qualified_invoice ? ' ✅ 適格' : ' ❌ 非適格')
          } />
          <InfoItem label="税抜合計" value={`¥${detail.total_amount_excluding_tax.toLocaleString()}`} />
          <InfoItem label="消費税" value={`¥${detail.total_tax_amount.toLocaleString()}`} />
          <InfoItem label="税込合計" value={`¥${detail.total_amount_including_tax.toLocaleString()} ${detail.currency}`} bold />
        </div>
      </div>

      {/* 承認状況 */}
      {(detail.required_roles && detail.required_roles.length > 0) && (
        <div style={{ ...card, marginTop: 16 }}>
          <h3 style={{ margin: '0 0 12px 0', fontSize: 16 }}>承認状況</h3>
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
            {detail.required_roles.map(role => {
              const roleLabels: Record<string, string> = { manager: '課長', director: '部長', executive: '役員' }
              const approved = detail.approvals?.some(a => a.role === role)
              return (
                <div key={role} style={{
                  padding: '6px 14px',
                  borderRadius: 16,
                  fontSize: 13,
                  fontWeight: 600,
                  background: approved ? '#dcfce7' : '#f3f4f6',
                  color: approved ? '#166534' : '#374151',
                  border: `1px solid ${approved ? '#86efac' : '#d1d5db'}`,
                }}>
                  {roleLabels[role] || role} {approved ? '承認済' : '未承認'}
                </div>
              )
            })}
          </div>
        </div>
      )}

      {/* 明細 */}
      <div style={{ ...card, marginTop: 16 }}>
        <h3 style={{ margin: '0 0 12px 0', fontSize: 16 }}>明細</h3>
        <table>
          <thead><tr style={{ borderBottom: '2px solid var(--gray-200)' }}>
            <th>No.</th><th>品目</th><th>税率</th><th>税抜金額</th><th>消費税</th>
          </tr></thead>
          <tbody>
            {detail.line_items?.map(li => (
              <tr key={li.line_number}>
                <td>{li.line_number}</td>
                <td>{li.description}</td>
                <td>{(li.tax_rate * 100).toFixed(0)}%</td>
                <td style={{ fontFamily: 'monospace' }}>¥{li.amount_excluding_tax.toLocaleString()}</td>
                <td style={{ fontFamily: 'monospace' }}>¥{li.tax_amount.toLocaleString()}</td>
              </tr>
            ))}
            {(!detail.line_items || detail.line_items.length === 0) && (
              <tr><td colSpan={5} style={{ textAlign: 'center', color: 'var(--gray-500)', padding: 24 }}>明細がありません</td></tr>
            )}
          </tbody>
        </table>
      </div>

      {/* 仕訳 */}
      {detail.journal_entries && detail.journal_entries.length > 0 && (
        <div style={{ ...card, marginTop: 16 }}>
          <h3 style={{ margin: '0 0 12px 0', fontSize: 16 }}>仕訳</h3>
          {detail.journal_entries.map(je => {
            const debitLines = je.lines?.filter(l => l.side === 'debit') || []
            const creditLines = je.lines?.filter(l => l.side === 'credit') || []
            return (
              <div key={je.id} style={{ border: '1px solid var(--gray-200)', borderRadius: 'var(--radius)', padding: 16, marginBottom: 12, background: 'var(--gray-50)' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 8 }}>
                  <span style={{ fontWeight: 600 }}>{je.type === 'accrual' ? '📝 費用計上' : '✅ 消込'}</span>
                  <span style={{ fontSize: 12, color: 'var(--gray-500)' }}>{je.status} | {je.id.slice(0, 8)}</span>
                </div>
                <p style={{ margin: '0 0 4px 0', fontSize: 13, color: 'var(--gray-700)' }}>{je.description}</p>
                {je.department && <p style={{ margin: '0 0 12px 0', fontSize: 13, color: 'var(--gray-500)' }}>部門: {je.department}</p>}

                {/* 帳簿レイアウト: 左=借方、右=貸方 */}
                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 0, border: '1px solid var(--gray-200)', borderRadius: 'var(--radius)', overflow: 'hidden' }}>
                  {/* 借方ヘッダー */}
                  <div style={{ padding: '8px 16px', background: '#eff6ff', borderBottom: '2px solid var(--gray-200)', borderRight: '1px solid var(--gray-200)', fontWeight: 600, fontSize: 13, color: '#1e40af' }}>
                    借方（かりかた）
                  </div>
                  {/* 貸方ヘッダー */}
                  <div style={{ padding: '8px 16px', background: '#fdf2f8', borderBottom: '2px solid var(--gray-200)', fontWeight: 600, fontSize: 13, color: '#9d174d' }}>
                    貸方（かしかた）
                  </div>

                  {/* 借方明細 */}
                  <div style={{ borderRight: '1px solid var(--gray-200)', background: '#fff' }}>
                    {debitLines.map((jl, i) => (
                      <div key={i} style={{ padding: '10px 16px', borderBottom: i < debitLines.length - 1 ? '1px solid var(--gray-100)' : 'none' }}>
                        <div style={{ fontWeight: 500 }}>{jl.account_name}<span style={{ color: 'var(--gray-400)', fontSize: 12 }}>（{jl.account_code}）</span></div>
                        <div style={{ fontFamily: 'monospace', fontSize: 15, marginTop: 2 }}>¥{jl.amount.toLocaleString()}</div>
                      </div>
                    ))}
                  </div>

                  {/* 貸方明細 */}
                  <div style={{ background: '#fff' }}>
                    {creditLines.map((jl, i) => (
                      <div key={i} style={{ padding: '10px 16px', borderBottom: i < creditLines.length - 1 ? '1px solid var(--gray-100)' : 'none' }}>
                        <div style={{ fontWeight: 500 }}>{jl.account_name}<span style={{ color: 'var(--gray-400)', fontSize: 12 }}>（{jl.account_code}）</span></div>
                        <div style={{ fontFamily: 'monospace', fontSize: 15, marginTop: 2 }}>¥{jl.amount.toLocaleString()}</div>
                      </div>
                    ))}
                  </div>
                </div>

                {/* 合計 */}
                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 0, marginTop: 0, border: '1px solid var(--gray-200)', borderTop: '2px solid var(--gray-300)', borderRadius: '0 0 var(--radius) var(--radius)', overflow: 'hidden' }}>
                  <div style={{ padding: '8px 16px', background: '#f8fafc', borderRight: '1px solid var(--gray-200)', fontFamily: 'monospace', fontWeight: 700 }}>
                    合計: ¥{je.total_debit.toLocaleString()}
                  </div>
                  <div style={{ padding: '8px 16px', background: '#f8fafc', fontFamily: 'monospace', fontWeight: 700 }}>
                    合計: ¥{je.total_credit.toLocaleString()}
                  </div>
                </div>
              </div>
            )
          })}
        </div>
      )}

      {/* 操作 */}
      <div style={{ ...card, marginTop: 16 }}>
        <h3 style={{ margin: '0 0 12px 0', fontSize: 16 }}>操作</h3>
        {msg && <p style={{ padding: 10, background: msg.startsWith('エラー') ? '#fee2e2' : '#dcfce7', borderRadius: 'var(--radius)', fontSize: 13, marginBottom: 12 }}>{msg}</p>}
        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
          {detail.status === 'received' && (
            <ActionButton label="申請完了（チェック + 仕訳生成）" color="var(--primary)" onClick={() => action(`${api}/invoices/${invoiceId}/submit`)} />
          )}
          {detail.status === 'pending_approval' && (
            <>
              <ActionButton label="承認" color="var(--success)" onClick={() => setActiveAction('approve')} />
              <ActionButton label="差し戻し" color="var(--danger)" onClick={() => setActiveAction('reject')} />
            </>
          )}
          {detail.status === 'journal_reviewing' && (
            <>
              {detail.journal_entries?.filter(je => je.status === 'auto_generated' || je.status === 'modified').map(je => (
                <ActionButton key={je.id} label={`仕訳確定して承認申請 (${je.id.slice(0, 8)})`} color="var(--warning)" onClick={() => action(`${api}/journals/${je.id}/confirm`)} />
              ))}
            </>
          )}
          {detail.status === 'approved' && (
            <ActionButton label="振込データ生成" color="var(--gray-700)" onClick={() => setActiveAction('transfer')} />
          )}
          {detail.status === 'paid' && (
            <p style={{ color: 'var(--gray-500)', fontSize: 13 }}>この請求書は支払い済みです。操作はありません。</p>
          )}
          {detail.status === 'rejected' && (
            <p style={{ color: 'var(--danger)', fontSize: 13 }}>差し戻し済みです。修正して再申請してください。</p>
          )}
        </div>

        {activeAction === 'approve' && (
          <div style={{ marginTop: 12, padding: 16, border: '1px solid var(--gray-200)', borderRadius: 'var(--radius)', background: 'var(--gray-50)' }}>
            <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
              <input value={approverID} onChange={e => setApproverID(e.target.value)} placeholder="承認者ID（例: user-001）" style={{ flex: 1 }} />
              <select value={approverRole} onChange={e => setApproverRole(e.target.value)} style={{ padding: '8px 12px', border: '1px solid var(--gray-300)', borderRadius: 'var(--radius)', background: '#fff' }}>
                <option value="manager">課長</option>
                <option value="director">部長</option>
                <option value="executive">役員</option>
              </select>
              <button onClick={() => { action(`${api}/invoices/${invoiceId}/approve`, { approver_id: approverID, role: approverRole }); setActiveAction('') }} style={{ padding: '8px 16px', background: 'var(--success)', color: '#fff', border: 'none', borderRadius: 'var(--radius)', fontWeight: 600 }}>承認を実行</button>
              <button onClick={() => setActiveAction('')} style={{ padding: '8px 16px', border: '1px solid var(--gray-300)', borderRadius: 'var(--radius)', background: '#fff' }}>キャンセル</button>
            </div>
          </div>
        )}

        {activeAction === 'reject' && (
          <div style={{ marginTop: 12, padding: 16, border: '1px solid var(--gray-200)', borderRadius: 'var(--radius)', background: 'var(--gray-50)' }}>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              <input value={rejectedBy} onChange={e => setRejectedBy(e.target.value)} placeholder="差し戻し者ID（例: user-001）" />
              <input value={rejectionReason} onChange={e => setRejectionReason(e.target.value)} placeholder="差し戻し理由（必須）" />
              <div style={{ display: 'flex', gap: 8 }}>
                <button onClick={() => { action(`${api}/invoices/${invoiceId}/reject`, { rejected_by: rejectedBy, reason: rejectionReason }); setActiveAction('') }} style={{ padding: '8px 16px', background: 'var(--danger)', color: '#fff', border: 'none', borderRadius: 'var(--radius)', fontWeight: 600 }}>差し戻しを実行</button>
                <button onClick={() => setActiveAction('')} style={{ padding: '8px 16px', border: '1px solid var(--gray-300)', borderRadius: 'var(--radius)', background: '#fff' }}>キャンセル</button>
              </div>
            </div>
          </div>
        )}

        {activeAction === 'transfer' && (
          <div style={{ marginTop: 12, padding: 16, border: '1px solid var(--gray-200)', borderRadius: 'var(--radius)', background: 'var(--gray-50)' }}>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 8 }}>
              <input value={transferForm.bank_name} onChange={e => setTransferForm({...transferForm, bank_name: e.target.value})} placeholder="銀行名" />
              <input value={transferForm.branch_name} onChange={e => setTransferForm({...transferForm, branch_name: e.target.value})} placeholder="支店名" />
              <input value={transferForm.account_number} onChange={e => setTransferForm({...transferForm, account_number: e.target.value})} placeholder="口座番号" />
              <input value={transferForm.account_holder} onChange={e => setTransferForm({...transferForm, account_holder: e.target.value})} placeholder="口座名義" />
              <input type="date" value={transferForm.scheduled_date} onChange={e => setTransferForm({...transferForm, scheduled_date: e.target.value})} />
            </div>
            <div style={{ display: 'flex', gap: 8, marginTop: 8 }}>
              <button onClick={() => { action(`${api}/transfers`, { invoice_id: invoiceId, ...transferForm }); setActiveAction('') }} style={{ padding: '8px 16px', background: 'var(--gray-700)', color: '#fff', border: 'none', borderRadius: 'var(--radius)', fontWeight: 600 }}>振込データを生成</button>
              <button onClick={() => setActiveAction('')} style={{ padding: '8px 16px', border: '1px solid var(--gray-300)', borderRadius: 'var(--radius)', background: '#fff' }}>キャンセル</button>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

function InfoItem({ label, value, bold }: { label: string; value: string; bold?: boolean }) {
  return (
    <div>
      <div style={{ fontSize: 12, color: 'var(--gray-500)', marginBottom: 2 }}>{label}</div>
      <div style={{ fontSize: 14, fontWeight: bold ? 700 : 400 }}>{value}</div>
    </div>
  )
}

function ActionButton({ label, color, onClick }: { label: string; color: string; onClick: () => void }) {
  return (
    <button onClick={onClick} style={{
      padding: '8px 18px',
      border: `1px solid ${color}`,
      borderRadius: 'var(--radius)',
      background: '#fff',
      color: color,
      fontWeight: 600,
      cursor: 'pointer',
    }}>{label}</button>
  )
}

const card: React.CSSProperties = {
  background: '#fff',
  borderRadius: 'var(--radius)',
  boxShadow: 'var(--shadow)',
  padding: 24,
}

const backBtn: React.CSSProperties = {
  padding: '6px 16px',
  border: '1px solid var(--gray-300)',
  borderRadius: 'var(--radius)',
  background: '#fff',
  cursor: 'pointer',
  fontSize: 14,
}
