import type { EpisodeMessage } from '../types';

interface HistoryPanelProps {
  episodes: EpisodeMessage[];
  onSelectEpisode: (episode: EpisodeMessage) => void;
  onClose: () => void;
}

export function HistoryPanel({ episodes, onSelectEpisode, onClose }: HistoryPanelProps) {
  const sortedEpisodes = [...episodes].reverse();

  return (
    <div className="absolute top-full right-0 mt-2 w-80 max-h-96 bg-[var(--bg-secondary)] border border-[var(--bg-tertiary)] rounded-lg shadow-xl z-50 overflow-hidden">
      {/* Header */}
      <div className="flex items-center justify-between px-3 py-2 border-b border-[var(--bg-tertiary)]">
        <h3 className="text-sm font-semibold">Episode History</h3>
        <button
          onClick={onClose}
          className="text-[var(--text-secondary)] hover:text-[var(--text-primary)] transition-colors"
        >
          ✕
        </button>
      </div>

      {/* Episode List */}
      <div className="overflow-y-auto max-h-80">
        {sortedEpisodes.length === 0 ? (
          <div className="px-3 py-8 text-center text-[var(--text-secondary)] text-sm">
            No episodes completed yet
          </div>
        ) : (
          <div className="divide-y divide-[var(--bg-tertiary)]">
            {sortedEpisodes.map((ep, index) => (
              <button
                key={`${ep.episode}-${ep.isEval ? 'eval' : 'train'}-${index}`}
                onClick={() => onSelectEpisode(ep)}
                className="w-full px-3 py-2 flex items-center justify-between hover:bg-[var(--bg-tertiary)] transition-colors text-left"
              >
                <div className="flex items-center gap-2">
                  <span className="text-sm font-mono text-[var(--text-secondary)]">
                    #{ep.episode}
                  </span>
                  {ep.isEval ? (
                    <span className="text-xs px-1.5 py-0.5 rounded bg-purple-500/20 text-purple-400 font-medium">
                      EVAL
                    </span>
                  ) : (
                    <span className="text-xs px-1.5 py-0.5 rounded bg-blue-500/20 text-blue-400">
                      TRAIN
                    </span>
                  )}
                  <span className="text-xs px-1.5 py-0.5 rounded bg-[var(--bg-tertiary)] text-[var(--text-secondary)]">
                    {ep.phase}
                  </span>
                </div>
                <div className="flex items-center gap-2">
                  <span
                    className={`text-sm font-mono font-bold ${
                      ep.return >= 0 ? 'text-green-400' : 'text-red-400'
                    }`}
                  >
                    {ep.return >= 0 ? '+' : ''}{ep.return.toFixed(2)}
                  </span>
                  <span className="text-[var(--text-secondary)]">→</span>
                </div>
              </button>
            ))}
          </div>
        )}
      </div>

      {/* Footer */}
      {sortedEpisodes.length > 0 && (
        <div className="px-3 py-2 border-t border-[var(--bg-tertiary)] text-xs text-[var(--text-secondary)]">
          {sortedEpisodes.length} episode{sortedEpisodes.length !== 1 ? 's' : ''} • Click to view details
        </div>
      )}
    </div>
  );
}

