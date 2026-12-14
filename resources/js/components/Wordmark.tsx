export default function Wordmark({ className = 'text-4xl' }: { className?: string }) {
    return <span className={`font-serif font-medium italic tracking-wide foil-text ${className}`}>Velvet</span>;
}
