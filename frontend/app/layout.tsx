import './globals.css';
import { Providers } from '@/store/providers';
export default function RootLayout({children}:{children:React.ReactNode}){return <html lang="id"><body><Providers>{children}</Providers></body></html>}
