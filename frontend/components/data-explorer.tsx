import { useMemo, useState, type ReactNode } from 'react'
import { Search } from 'lucide-react'
import { BlankState } from './portal-parts'

export type ExplorerRow = { id: string; cells: ReactNode[]; searchText: string; status?: string }
type Props = { headings: string[]; rows: ExplorerRow[]; available: boolean; searchLabel: string; statusOptions?: string[]; emptyTitle: string; emptyDescription: string; pageSize?: number }
export function DataExplorer({ headings, rows, available, searchLabel, statusOptions = [], emptyTitle, emptyDescription, pageSize = 10 }: Props) {
  const [search, setSearch] = useState('')
  const [status, setStatus] = useState('')
  const [page, setPage] = useState(1)
  const filtered = useMemo(() => rows.filter(row => row.searchText.toLocaleLowerCase().includes(search.trim().toLocaleLowerCase()) && (!status || row.status === status)), [rows, search, status])
  const pages = Math.max(1, Math.ceil(filtered.length / pageSize))
  const currentPage = Math.min(page, pages)
  const displayed = filtered.slice((currentPage - 1) * pageSize, currentPage * pageSize)
  return <><div className="portal-filters"><label className="portal-search"><Search size={17}/><span className="sr-only">{searchLabel}</span><input placeholder={searchLabel} value={search} disabled={!available} onChange={event => { setSearch(event.target.value); setPage(1) }}/></label><label className="filter-select"><span className="sr-only">Filter by status</span><select value={status} disabled={!available} onChange={event => { setStatus(event.target.value); setPage(1) }}><option value="">All statuses</option>{statusOptions.map(option => <option key={option} value={option}>{option}</option>)}</select></label><button className="filter-reset" type="button" disabled={!available || (!search && !status)} onClick={() => { setSearch(''); setStatus(''); setPage(1) }}>Clear filters</button></div><div className="portal-table-wrap"><div className="portal-table-scroll"><table className="portal-table"><thead><tr>{headings.map(heading => <th scope="col" key={heading}>{heading}</th>)}</tr></thead><tbody>{displayed.map(row => <tr key={row.id}>{row.cells.map((cell, index) => <td key={index}>{cell}</td>)}</tr>)}</tbody></table></div>{displayed.length === 0 && <BlankState title={available && (search || status) ? 'No matching records' : emptyTitle} description={available && (search || status) ? 'Try a different search or filter.' : emptyDescription}/>}</div>{available && filtered.length > 0 && <div className="pagination"><span>Page {currentPage} of {pages} · {filtered.length} records</span><div><button type="button" aria-label="Previous page" disabled={currentPage <= 1} onClick={() => setPage(currentPage - 1)}>‹</button><button type="button" aria-label="Next page" disabled={currentPage >= pages} onClick={() => setPage(currentPage + 1)}>›</button></div></div>}</>
}
