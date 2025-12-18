import type { StateDTO } from '../types';

interface InfoPanelProps {
  state: StateDTO | null;
}

function formatTime(seconds: number): string {
  const mins = Math.floor(seconds / 60);
  const secs = Math.floor(seconds % 60);
  return `${mins}:${secs.toString().padStart(2, '0')}`;
}

function ProgressBar({ value, max, color }: { value: number; max: number; color: string }) {
  const percent = Math.min(100, (value / max) * 100);
  return (
    <div className="h-1.5 bg-[var(--bg-tertiary)] rounded-full overflow-hidden">
      <div
        className="h-full transition-all duration-300"
        style={{ width: `${percent}%`, backgroundColor: color }}
      />
    </div>
  );
}

function Stat({ label, value }: { label: string; value: string | number }) {
  return (
    <div className="flex justify-between items-center text-sm">
      <span className="text-[var(--text-secondary)]">{label}</span>
      <span className="font-mono">{value}</span>
    </div>
  );
}

export function InfoPanel({ state }: InfoPanelProps) {
  const metrics = state?.metrics;
  const counts = state?.agentCounts;

  return (
    <div className="space-y-3 h-full overflow-y-auto">
      {/* Training Metrics */}
      <div>
        <h4 className="text-xs font-semibold text-[var(--text-secondary)] uppercase mb-2">Training</h4>
        <div className="space-y-1">
          <Stat label="Episode" value={metrics ? `${metrics.episode}/${metrics.totalEpisodes}` : '-'} />
          <Stat label="Phase" value={metrics?.phase ?? '-'} />
          <Stat label="Epsilon" value={metrics?.epsilon?.toFixed(3) ?? '-'} />
          <Stat label="Return" value={metrics?.episodeReturn?.toFixed(2) ?? '-'} />
        </div>
        {metrics && (
          <div className="mt-2">
            <ProgressBar value={metrics.episode} max={metrics.totalEpisodes} color="var(--accent-blue)" />
          </div>
        )}
      </div>

      {/* Simulation Time */}
      <div>
        <h4 className="text-xs font-semibold text-[var(--text-secondary)] uppercase mb-2">Simulation</h4>
        <Stat label="Time" value={state ? `${formatTime(state.nowSec)} / ${formatTime(state.maxSimSec)}` : '-'} />
        {state && (
          <div className="mt-2">
            <ProgressBar value={state.nowSec} max={state.maxSimSec} color="var(--accent-purple)" />
          </div>
        )}
      </div>

      {/* Agent Stats */}
      <div>
        <h4 className="text-xs font-semibold text-[var(--text-secondary)] uppercase mb-2">Agents</h4>
        <div className="space-y-1">
          <Stat label="Total" value={counts?.total ?? '-'} />
          <Stat label="Pending" value={counts?.pending ?? '-'} />
          <Stat label="Active" value={counts?.active ?? '-'} />
          <Stat label="Boarded" value={counts?.boarded ?? '-'} />
          <Stat label="Missed" value={counts?.missed ?? '-'} />
        </div>
        {counts && counts.total > 0 && (
          <div className="mt-2 flex gap-0.5 h-2">
            <div
              className="bg-gray-500 rounded-sm transition-all"
              style={{ width: `${(counts.pending / counts.total) * 100}%` }}
              title="Pending"
            />
            <div
              className="bg-blue-500 rounded-sm transition-all"
              style={{ width: `${(counts.active / counts.total) * 100}%` }}
              title="Active"
            />
            <div
              className="bg-green-500 rounded-sm transition-all"
              style={{ width: `${(counts.boarded / counts.total) * 100}%` }}
              title="Boarded"
            />
            <div
              className="bg-red-500 rounded-sm transition-all"
              style={{ width: `${(counts.missed / counts.total) * 100}%` }}
              title="Missed"
            />
          </div>
        )}
      </div>

      {/* DQN Stats */}
      <div>
        <h4 className="text-xs font-semibold text-[var(--text-secondary)] uppercase mb-2">DQN</h4>
        <div className="space-y-1">
          <Stat label="Decisions" value={metrics?.decisions ?? '-'} />
          <Stat label="Replay" value={metrics?.replayBufferSize ?? '-'} />
          <Stat label="Train Steps" value={metrics?.trainSteps ?? '-'} />
          <Stat label="Avg Loss" value={metrics?.avgLoss?.toFixed(6) ?? '-'} />
        </div>
      </div>

      {/* Episode Stats */}
      <div>
        <h4 className="text-xs font-semibold text-[var(--text-secondary)] uppercase mb-2">Episode Stats</h4>
        
        {/* POI Usage */}
        {state?.stats && Object.keys(state.stats.poiUsage).length > 0 && (
          <div className="mb-2">
            <span className="text-xs text-[var(--text-secondary)]">POI Usage:</span>
            <div className="flex flex-wrap gap-1 mt-1">
              {Object.entries(state.stats.poiUsage)
                .filter(([, count]) => count > 0)
                .sort(([, a], [, b]) => b - a)
                .map(([type, count]) => (
                  <span
                    key={type}
                    className="text-xs px-1.5 py-0.5 rounded bg-[var(--bg-tertiary)]"
                    title={type}
                  >
                    {getPOIIcon(type)}{count}
                  </span>
                ))}
            </div>
          </div>
        )}

        {/* Action Counts */}
        {state?.stats && Object.keys(state.stats.actionCounts).length > 0 && (
          <div className="mb-2">
            <span className="text-xs text-[var(--text-secondary)]">Actions:</span>
            <div className="flex flex-wrap gap-1 mt-1">
              {Object.entries(state.stats.actionCounts)
                .filter(([, count]) => count > 0)
                .sort(([, a], [, b]) => b - a)
                .slice(0, 8) // Show top 8 actions
                .map(([action, count]) => (
                  <span
                    key={action}
                    className="text-xs px-1.5 py-0.5 rounded bg-[var(--bg-tertiary)]"
                    title={action}
                  >
                    {getActionIcon(action)}{count}
                  </span>
                ))}
              {/* Queue Abandons */}
              {(state?.stats?.queueAbandons ?? 0) > 0 && (
                <span
                  className="text-xs px-1.5 py-0.5 rounded bg-[var(--bg-tertiary)]"
                  title="Queue Abandons"
                >
                  🏃{state?.stats?.queueAbandons}
                </span>
              )}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}

function getPOIIcon(type: string): string {
  switch (type) {
    case 'food': return '🍔';
    case 'drink': return '🥤';
    case 'wc': return '🚽';
    case 'urinal': return '🚾';
    case 'bench': return '💺';
    case 'social_spot': return '💬';
    case 'calm_spot': return '🧘';
    case 'smoking_area': return '🚬';
    default: return '📍';
  }
}

function getActionIcon(action: string): string {
  switch (action) {
    case 'progress': return '🚶';
    case 'food': return '🍔';
    case 'drink': return '🥤';
    case 'pee': return '🚽';
    case 'poo': return '💩';
    case 'pee_on_ground': return '😳';
    case 'poo_on_ground': return '😱';
    case 'bench': return '💺';
    case 'social': return '💬';
    case 'calm': return '🧘';
    case 'smoke': return '🚬';
    case 'sleep_on_ground': return '😴';
    case 'talk_to_passenger': return '🗣️';
    case 'wait': return '⏳';
    default: return '❓';
  }
}

