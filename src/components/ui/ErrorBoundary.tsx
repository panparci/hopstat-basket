import React, { ErrorInfo, ReactNode } from 'react';

interface Props {
  children: ReactNode;
}

interface State {
  hasError: boolean;
  error: Error | null;
  errorInfo: ErrorInfo | null;
}

/** Vite/Safari after deploy: old tab still imports deleted hashed chunks. */
function isChunkLoadError(error: Error | null): boolean {
  const msg = error?.message || '';
  return /Importing a module script failed|Failed to fetch dynamically imported module|Loading chunk [\d]+ failed|ChunkLoadError/i.test(msg);
}

const RELOAD_KEY = 'hs_chunk_reload_at';

function tryReloadOnceForChunkError(error: Error): boolean {
  if (!isChunkLoadError(error)) return false;
  try {
    const last = Number(sessionStorage.getItem(RELOAD_KEY) || 0);
    // avoid reload loops within 15s
    if (Date.now() - last < 15_000) return false;
    sessionStorage.setItem(RELOAD_KEY, String(Date.now()));
    // bypass bfcache: replace with cache-busted URL
    const u = new URL(window.location.href);
    u.searchParams.set('_hs', String(Date.now()));
    window.location.replace(u.toString());
    return true;
  } catch {
    return false;
  }
}

export class ErrorBoundary extends React.Component<Props, State> {
  constructor(props: Props) {
    super(props);
    this.state = {
      hasError: false,
      error: null,
      errorInfo: null,
    };
  }

  public static getDerivedStateFromError(error: Error): State {
    return { hasError: true, error, errorInfo: null };
  }

  public componentDidCatch(error: Error, errorInfo: ErrorInfo) {
    console.error('Uncaught error:', error, errorInfo);
    if (tryReloadOnceForChunkError(error)) return;
    this.setState({ errorInfo });
  }

  public render() {
    if (this.state.hasError) {
      const chunky = isChunkLoadError(this.state.error);
      return (
        <div className="min-h-screen bg-zinc-50 dark:bg-zinc-950 flex items-center justify-center p-4">
          <div className="max-w-md w-full bg-white dark:bg-zinc-900 rounded-3xl p-8 shadow-xl border border-zinc-200 dark:border-zinc-800">
            <div className="w-16 h-16 bg-red-100 dark:bg-red-900/20 rounded-2xl flex items-center justify-center mb-6">
              <svg className="w-8 h-8 text-red-600 dark:text-red-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
              </svg>
            </div>
            <h1 className="text-2xl font-bold text-zinc-900 dark:text-white mb-2">
              {chunky ? 'App baru sudah di-deploy' : 'Something went wrong'}
            </h1>
            <p className="text-zinc-500 dark:text-zinc-400 mb-6">
              {chunky
                ? 'Tab ini masih memuat file JS lama yang sudah diganti. Muat ulang untuk ambil versi terbaru.'
                : "An unexpected error occurred. We've logged the details and will look into it."}
            </p>

            {this.state.error && (
              <div className="bg-zinc-100 dark:bg-zinc-800 rounded-xl p-4 mb-6 overflow-auto max-h-40">
                <p className="text-xs font-mono text-red-600 dark:text-red-400 mb-2">
                  {this.state.error.toString()}
                </p>
                {this.state.errorInfo && (
                  <pre className="text-xs text-zinc-500 dark:text-zinc-500 leading-tight">
                    {this.state.errorInfo.componentStack}
                  </pre>
                )}
              </div>
            )}

            <button
              onClick={() => {
                const u = new URL(window.location.href);
                u.searchParams.set('_hs', String(Date.now()));
                window.location.replace(u.toString());
              }}
              className="w-full py-3 bg-brand-navy dark:bg-brand-orange text-white dark:text-white rounded-xl font-bold hover:opacity-90 transition-opacity"
            >
              {chunky ? 'Muat ulang versi baru' : 'Reload Application'}
            </button>
          </div>
        </div>
      );
    }

    return this.props.children;
  }
}
