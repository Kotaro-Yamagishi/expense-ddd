import { useState } from 'react'
import { InvoiceList } from './components/InvoiceList'
import { InvoiceDetail } from './components/InvoiceDetail'
import { CreateInvoice } from './components/CreateInvoice'
import { MemberList } from './components/MemberList'
import { ApprovalRules } from './components/ApprovalRules'

const API = 'http://localhost:8080'

type Page = 'list' | 'detail' | 'create' | 'members' | 'rules'

function App() {
  const [page, setPage] = useState<Page>('list')
  const [selectedInvoiceId, setSelectedInvoiceId] = useState<string>('')

  const navigate = (p: Page, id?: string) => {
    setPage(p)
    if (id) setSelectedInvoiceId(id)
  }

  return (
    <div style={{ maxWidth: 1100, margin: '0 auto', padding: '24px 32px' }}>
      <header style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 32, paddingBottom: 16, borderBottom: '1px solid var(--gray-200)' }}>
        <h1 style={{ margin: 0, fontSize: 22, fontWeight: 700, color: 'var(--gray-900)' }}>
          <span style={{ color: 'var(--primary)' }}>expense</span>-ddd
        </h1>
        <nav style={{ display: 'flex', gap: 8 }}>
          {[
            { key: 'list' as Page, label: '請求書一覧' },
            { key: 'create' as Page, label: '+ 請求書登録' },
            { key: 'members' as Page, label: 'メンバー' },
            { key: 'rules' as Page, label: '承認ルール' },
          ].map(({ key, label }) => (
            <button key={key} onClick={() => navigate(key)} style={{
              padding: '8px 20px',
              border: page === key ? '2px solid var(--primary)' : '1px solid var(--gray-300)',
              background: page === key ? 'var(--primary-light)' : '#fff',
              borderRadius: 'var(--radius)',
              fontWeight: page === key ? 600 : 400,
              color: page === key ? 'var(--primary)' : 'var(--gray-700)',
            }}>{label}</button>
          ))}
        </nav>
      </header>

      <main>
        {page === 'list' && <InvoiceList api={API} onSelect={(id) => navigate('detail', id)} />}
        {page === 'detail' && <InvoiceDetail api={API} invoiceId={selectedInvoiceId} onBack={() => navigate('list')} />}
        {page === 'create' && <CreateInvoice api={API} onCreated={() => navigate('list')} />}
        {page === 'members' && <MemberList api={API} />}
        {page === 'rules' && <ApprovalRules api={API} />}
      </main>
    </div>
  )
}

export default App
