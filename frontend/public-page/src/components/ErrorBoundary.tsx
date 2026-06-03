import { Component, type ErrorInfo, type ReactNode } from 'react';

interface ErrorBoundaryProps {
  children: ReactNode;
}

interface ErrorBoundaryState {
  error: Error | null;
}

export class ErrorBoundary extends Component<ErrorBoundaryProps, ErrorBoundaryState> {
  state: ErrorBoundaryState = { error: null };

  static getDerivedStateFromError(error: Error): ErrorBoundaryState {
    return { error };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('[yumi-public-page] render failed', error, info.componentStack);
  }

  render() {
    if (!this.state.error) return this.props.children;

    return (
      <div className="min-h-screen flex items-center justify-center p-6 text-center">
        <div className="glass rounded-2xl max-w-lg px-6 py-8 border-danger/30">
          <div className="text-danger text-sm font-mono mb-3">Public page failed to render</div>
          <div className="text-text-secondary text-xs break-words mb-5">
            {this.state.error.message || 'Unknown render error'}
          </div>
          <button
            className="px-5 py-2 text-sm font-mono font-medium tracking-wide rounded-lg border border-border text-accent hover:bg-accent/10 transition-colors"
            onClick={() => window.location.reload()}
          >
            Reload
          </button>
        </div>
      </div>
    );
  }
}
