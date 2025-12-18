import type { AgentDTO, NodeDTO } from '../types';

interface AgentPanelProps {
  agent: AgentDTO | null;
  nodes: NodeDTO[];
  nowSec: number;
}

function NeedBar({ label, value, icon, color }: { label: string; value: number; icon: string; color: string }) {
  const percent = Math.min(100, value * 100);
  const isHigh = value > 0.7;
  const isCritical = value > 0.9;
  
  return (
    <div className="space-y-1">
      <div className="flex justify-between text-xs">
        <span className="flex items-center gap-1">
          <span>{icon}</span>
          <span className={isHigh ? (isCritical ? 'text-red-400' : 'text-yellow-400') : 'text-[var(--text-secondary)]'}>
            {label}
          </span>
        </span>
        <span className={`font-mono ${isHigh ? (isCritical ? 'text-red-400' : 'text-yellow-400') : ''}`}>
          {(value * 100).toFixed(0)}%
        </span>
      </div>
      <div className="h-2 bg-[var(--bg-tertiary)] rounded-full overflow-hidden">
        <div
          className="h-full transition-all duration-200 rounded-full"
          style={{
            width: `${percent}%`,
            backgroundColor: isCritical ? '#ef4444' : (isHigh ? '#eab308' : color),
          }}
        />
      </div>
    </div>
  );
}

function getStageInfo(stage: string): { label: string; icon: string; color: string } {
  switch (stage) {
    case 'to_checkin':
      return { label: 'Going to Check-in', icon: '🎫', color: '#8b5cf6' };
    case 'to_security':
      return { label: 'Going to Security', icon: '🔐', color: '#f97316' };
    case 'to_gate':
      return { label: 'Going to Gate', icon: '🚪', color: '#06b6d4' };
    case 'to_plane':
      return { label: 'Going to Plane', icon: '✈️', color: '#84cc16' };
    case 'done':
      return { label: 'Done', icon: '✅', color: '#22c55e' };
    default:
      return { label: stage, icon: '❓', color: '#6b7280' };
  }
}

function formatTime(seconds: number): string {
  const mins = Math.floor(Math.abs(seconds) / 60);
  const secs = Math.floor(Math.abs(seconds) % 60);
  const sign = seconds < 0 ? '-' : '';
  return `${sign}${mins}:${secs.toString().padStart(2, '0')}`;
}

export function AgentPanel({ agent, nodes, nowSec }: AgentPanelProps) {
  if (!agent) {
    return (
      <div className="card h-full flex items-center justify-center text-[var(--text-secondary)]">
        <div className="text-center">
          <div className="text-4xl mb-2">👤</div>
          <p className="text-sm">Select an agent on the map</p>
          <p className="text-xs mt-1">Click on a colored dot</p>
        </div>
      </div>
    );
  }

  const stageInfo = getStageInfo(agent.stage);
  const timeUntilDepart = agent.departAtSec - nowSec;
  const currentNode = nodes[agent.posNode];
  const targetNode = agent.task.active ? nodes[agent.task.targetNode] : null;

  return (
    <div className="card h-full overflow-y-auto">
      {/* Header */}
      <div className="flex items-center justify-between mb-4">
        <h3 className="font-semibold">Agent #{agent.id}</h3>
        <div className="flex items-center gap-2">
          {agent.boarded && (
            <span className="px-2 py-0.5 bg-green-500/20 text-green-400 rounded text-xs">
              Boarded
            </span>
          )}
          {agent.missed && (
            <span className="px-2 py-0.5 bg-red-500/20 text-red-400 rounded text-xs">
              Missed
            </span>
          )}
          {!agent.done && (
            <span className="px-2 py-0.5 bg-blue-500/20 text-blue-400 rounded text-xs">
              Active
            </span>
          )}
        </div>
      </div>

      {/* Stage */}
      <div className="mb-4 p-3 rounded-lg" style={{ backgroundColor: `${stageInfo.color}20` }}>
        <div className="flex items-center gap-2">
          <span className="text-xl">{stageInfo.icon}</span>
          <div>
            <div className="font-medium" style={{ color: stageInfo.color }}>
              {stageInfo.label}
            </div>
            <div className="text-xs text-[var(--text-secondary)]">
              Zone: {['Landside', 'Airside', 'Tarmac'][agent.zone] || 'Unknown'}
            </div>
          </div>
        </div>
      </div>

      {/* Flight Info */}
      <div className="mb-4">
        <h4 className="text-xs font-semibold text-[var(--text-secondary)] uppercase mb-2">
          Flight Info
        </h4>
        <div className="grid grid-cols-2 gap-2 text-sm">
          <div>
            <span className="text-[var(--text-secondary)]">Departs in:</span>
            <div className={`font-mono ${timeUntilDepart < 600 ? 'text-red-400' : (timeUntilDepart < 1200 ? 'text-yellow-400' : '')}`}>
              {formatTime(timeUntilDepart)}
            </div>
          </div>
          <div>
            <span className="text-[var(--text-secondary)]">Score:</span>
            <div className={`font-mono ${agent.score >= 0 ? 'text-green-400' : 'text-red-400'}`}>
              {agent.score.toFixed(2)}
            </div>
          </div>
        </div>
      </div>

      {/* Current Task */}
      {agent.task.active && (
        <div className="mb-4">
          <h4 className="text-xs font-semibold text-[var(--text-secondary)] uppercase mb-2">
            Current Task
          </h4>
          <div className="p-2 bg-[var(--bg-tertiary)] rounded text-sm">
            <div className="flex justify-between">
              <span className="capitalize">{agent.task.action.replace('_', ' ')}</span>
              <span className="font-mono text-[var(--text-secondary)]">
                {agent.task.remainSec.toFixed(0)}s
              </span>
            </div>
            {targetNode && (
              <div className="text-xs text-[var(--text-secondary)] mt-1">
                Target: {targetNode.type} (Node {targetNode.id})
              </div>
            )}
          </div>
        </div>
      )}

      {/* Location */}
      <div className="mb-4">
        <h4 className="text-xs font-semibold text-[var(--text-secondary)] uppercase mb-2">
          Location
        </h4>
        <div className="text-sm">
          <div className="flex justify-between">
            <span className="text-[var(--text-secondary)]">Node:</span>
            <span className="font-mono">#{agent.posNode}</span>
          </div>
          {currentNode && (
            <div className="flex justify-between">
              <span className="text-[var(--text-secondary)]">Type:</span>
              <span className="capitalize">{currentNode.type.replace('_', ' ')}</span>
            </div>
          )}
          <div className="flex justify-between">
            <span className="text-[var(--text-secondary)]">Position:</span>
            <span className="font-mono">
              ({agent.posX.toFixed(1)}, {agent.posY.toFixed(1)})
            </span>
          </div>
        </div>
      </div>

      {/* Needs */}
      <div>
        <h4 className="text-xs font-semibold text-[var(--text-secondary)] uppercase mb-2">
          Needs
        </h4>
        <div className="space-y-2">
          <NeedBar label="Hunger" value={agent.needs.hunger} icon="🍔" color="#ef4444" />
          <NeedBar label="Thirst" value={agent.needs.thirst} icon="💧" color="#3b82f6" />
          <NeedBar label="Pee" value={agent.needs.pee} icon="🚽" color="#a855f7" />
          <NeedBar label="Poo" value={agent.needs.poo} icon="💩" color="#78716c" />
          <NeedBar label="Tired" value={agent.needs.tired} icon="😴" color="#6b7280" />
          <NeedBar label="Social" value={agent.needs.social} icon="💬" color="#ec4899" />
          <NeedBar label="Panic" value={agent.needs.panic} icon="😰" color="#ef4444" />
          <NeedBar label="Smoke" value={agent.needs.smoke} icon="🚬" color="#9ca3af" />
        </div>
      </div>

      {/* Route */}
      <div className="mt-4">
        <h4 className="text-xs font-semibold text-[var(--text-secondary)] uppercase mb-2">
          Assigned Route
        </h4>
        <div className="flex items-center gap-1 text-xs flex-wrap">
          {[
            { label: 'Checkin', node: agent.checkinNode, done: agent.stage !== 'to_checkin' },
            { label: 'Security', node: agent.secEntry, done: ['to_gate', 'to_plane', 'done'].includes(agent.stage) },
            { label: 'Gate', node: agent.gateNode, done: ['to_plane', 'done'].includes(agent.stage) },
            { label: 'Plane', node: agent.planeNode, done: agent.stage === 'done' },
          ].map((step, i, arr) => (
            <span key={step.label} className="flex items-center gap-1">
              <span
                className={`px-1.5 py-0.5 rounded ${
                  step.done
                    ? 'bg-green-500/20 text-green-400'
                    : 'bg-[var(--bg-tertiary)] text-[var(--text-secondary)]'
                }`}
              >
                {step.label} ({step.node})
              </span>
              {i < arr.length - 1 && <span className="text-[var(--text-secondary)]">→</span>}
            </span>
          ))}
        </div>
      </div>
    </div>
  );
}

