// MascotAvatar — small inline mascot for thinking state
// Renders the flame mascot with a breathing animation when active

export default function MascotAvatar({ active = false, size = 20 }: { active?: boolean; size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 100 120"
      fill="none"
      className={active ? 'mascot-breathe' : ''}
      style={{ display: 'block' }}
    >
      {/* Warm flame gradient */}
      <defs>
        <radialGradient id="mabg" cx="50%" cy="38%" r="52%">
          <stop offset="0%" stopColor="#fffbe6"/>
          <stop offset="20%" stopColor="#ffe066"/>
          <stop offset="45%" stopColor="#ffb347"/>
          <stop offset="75%" stopColor="#ff6b35"/>
          <stop offset="100%" stopColor="#c1121f"/>
        </radialGradient>
        <radialGradient id="masp" cx="50%" cy="50%" r="50%">
          <stop offset="0%" stopColor="#ffffff"/>
          <stop offset="100%" stopColor="#a371f7"/>
        </radialGradient>
        <linearGradient id="mafl" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stopColor="#ffb347" stopOpacity="0.45"/>
          <stop offset="100%" stopColor="#ff6b35" stopOpacity="0.15"/>
        </linearGradient>
        <linearGradient id="mafr" x1="1" y1="0" x2="0" y2="1">
          <stop offset="0%" stopColor="#ffb347" stopOpacity="0.35"/>
          <stop offset="100%" stopColor="#ff6b35" stopOpacity="0.1"/>
        </linearGradient>
      </defs>

      {/* Round blob body */}
      <path d="M50 12 C68 32 84 58 82 76 C80 92 66 104 50 104 C34 104 20 92 18 76 C16 58 32 32 50 12Z"
            fill="url(#mabg)"/>

      {/* Crystal facets */}
      <path d="M50 12 C38 30 20 54 18 76 C20 62 28 44 40 40 Z" fill="url(#mafl)"/>
      <path d="M50 12 C62 30 80 54 82 76 C80 62 72 44 60 40 Z" fill="url(#mafr)"/>
      <path d="M50 12 C52 30 54 50 52 70 C54 50 56 30 50 12 Z" fill="#fffbe6" opacity="0.2"/>

      {/* Sparkle */}
      <path d="M50 30 L51.5 38 L60 39.5 L51.5 41 L50 49 L48.5 41 L40 39.5 L48.5 38 Z"
            fill="url(#masp)" opacity="0.85"/>

      {/* Eyes */}
      <rect x="33" y="52" width="5" height="5" rx="1.2" fill="#2c1810"/>
      <rect x="62" y="52" width="5" height="5" rx="1.2" fill="#2c1810"/>
      <rect x="34" y="53" width="2" height="2" rx="0.5" fill="white" opacity="0.6"/>
      <rect x="63" y="53" width="2" height="2" rx="0.5" fill="white" opacity="0.6"/>

      {/* Smile */}
      <path d="M43 64 Q50 72 57 64" stroke="#2c1810" strokeWidth="2.2" strokeLinecap="round" fill="none"/>

      {/* Blush */}
      <ellipse cx="27" cy="60" rx="4.5" ry="3" fill="#ff6b35" opacity="0.4"/>
      <ellipse cx="73" cy="60" rx="4.5" ry="3" fill="#ff6b35" opacity="0.4"/>

      {/* Little arms */}
      <path d="M18 72 C10 64 8 58 14 48" stroke="#ff6b35" strokeWidth="5" strokeLinecap="round" fill="none"/>
      <path d="M82 72 C90 64 92 58 86 48" stroke="#ff6b35" strokeWidth="5" strokeLinecap="round" fill="none"/>

      {/* Tail wisps */}
      <path d="M36 100 C32 107 28 111 26 113" stroke="#c1121f" strokeWidth="1.5" strokeLinecap="round" fill="none" opacity="0.4"/>
      <path d="M64 100 C68 107 72 111 74 113" stroke="#c1121f" strokeWidth="1.5" strokeLinecap="round" fill="none" opacity="0.4"/>
    </svg>
  )
}
