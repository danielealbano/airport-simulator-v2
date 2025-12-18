import type { StateDTO } from '../types';

interface InfoPanelProps {
  state: StateDTO | null;
  connected: boolean;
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

export function InfoPanel({ state, connected }: InfoPanelProps) {
  const metrics = state?.metrics;
  const counts = state?.agentCounts;

  return (
    <div className="space-y-3 h-full overflow-y-auto">
      {/* Connection status */}
      <div className="flex items-center gap-2 text-xs">
        <div className={`w-2 h-2 rounded-full ${connected ? 'bg-green-500' : 'bg-red-500'}`} />
        <span className="text-[var(--text-secondary)]">
          {connected ? 'Connected' : 'Disconnected'}
        </span>
      </div>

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
          <Stat label="Active" value={counts?.active ?? '-'} />
          <Stat label="Boarded" value={counts?.boarded ?? '-'} />
          <Stat label="Missed" value={counts?.missed ?? '-'} />
        </div>
        {counts && counts.total > 0 && (
          <div className="mt-2 flex gap-0.5 h-2">
            <div
              className="bg-blue-500 rounded-sm transition-all"
              style={{ width: `${(counts.active / counts.total) * 100}%` }}
            />
            <div
              className="bg-green-500 rounded-sm transition-all"
              style={{ width: `${(counts.boarded / counts.total) * 100}%` }}
            />
            <div
              className="bg-red-500 rounded-sm transition-all"
              style={{ width: `${(counts.missed / counts.total) * 100}%` }}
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
        </div>
      </div>
    </div>
  );
}

