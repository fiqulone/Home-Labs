export const mascots = [
  { name: 'Rumi', color: '#f4b740', extra: <path d="M46 14q4-12 14-9-2 9-14 9z" fill="#7fd1a4" /> },
  { name: 'Popi', color: '#ef7b5c', extra: <g fill="#fff3cf"><circle cx="38" cy="18" r="9" /><circle cx="50" cy="12" r="10" /><circle cx="62" cy="18" r="9" /></g> },
  { name: 'Bimo', color: '#7fd1a4', extra: <><path d="M13 56C8 2 92 2 87 56" fill="none" stroke="#eef4ea" strokeWidth="5" /><g fill="#eef4ea"><rect x="7" y="48" width="13" height="22" rx="6" /><rect x="80" y="48" width="13" height="22" rx="6" /></g></> },
  { name: 'Luna', color: '#b9a7f2', extra: <><path d="M28 30Q42-2 76 12L62 30z" fill="#4b5fa8" /><circle cx="78" cy="13" r="6" fill="#fff3cf" /></> },
  { name: 'Kiko', color: '#8ecae6', extra: <><path d="M20 40L19 9l25 14zM80 40l1-31-25 14z" fill="#8ecae6" /><path d="M25 27v-10l9 7zM75 27v-10l-9 7z" fill="#f7a8b8" /></> }
]

export function Mascot({ index }: { index: number }) {
  const m = mascots[index] ?? mascots[0]
  return (
    <svg viewBox="0 0 100 100" aria-hidden="true">
      {m.extra}
      <path d="M14 46L50 18l36 28v40q0 8-8 8H22q-8 0-8-8z" fill={m.color} />
      <g fill="#10272b"><ellipse cx="36" cy="54" rx="5" ry="7" /><ellipse cx="64" cy="54" rx="5" ry="7" /><path d="M41 65q9 11 18 0z" /></g>
      <g fill="#fff"><circle cx="38" cy="51" r="2" /><circle cx="66" cy="51" r="2" /></g>
      <g fill="#e8604c" opacity=".45"><circle cx="26" cy="65" r="5" /><circle cx="74" cy="65" r="5" /></g>
      <path d="M45 76l13 7-13 7z" fill="#10272b" />
    </svg>
  )
}
