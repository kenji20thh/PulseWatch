export default function Pulse({ className = "" }: { className?: string }) {
  return (
    <svg viewBox="0 0 120 32" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" className={className} aria-hidden>
      <path d="M2 18h28l7-11 10 22 9-27 9 22 6-6h47" />
    </svg>
  );
}
