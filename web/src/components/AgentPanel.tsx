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

function StageProgress({ stage }: { stage: string }) {
  const stages = [
    { key: 'checkin', icon: '🎫', label: 'Check-in', doneAfter: ['to_security', 'to_gate', 'done'] },
    { key: 'security', icon: '🔐', label: 'Security', doneAfter: ['to_gate', 'done'] },
    { key: 'gate', icon: '🛫', label: 'Gate', doneAfter: ['done'] },
  ];

  return (
    <div className="flex items-center gap-3">
      {stages.map((s, i) => {
        const isDone = s.doneAfter.includes(stage);
        return (
          <div key={s.key} className="flex items-center gap-1">
            <span
              className={`text-base transition-opacity ${isDone ? 'opacity-100' : 'opacity-30 grayscale'}`}
              title={`${s.label}: ${isDone ? 'Done' : 'Pending'}`}
            >
              {s.icon}
            </span>
            {i < stages.length - 1 && (
              <span className={`text-xs ${isDone ? 'text-green-400' : 'text-[var(--text-secondary)] opacity-30'}`}>→</span>
            )}
          </div>
        );
      })}
    </div>
  );
}

function getActionInfo(action: string): { label: string; icon: string; color: string } {
  switch (action) {
    case 'progress':
      return { label: 'Walking', icon: '🚶', color: '#3b82f6' };
    case 'food':
      return { label: 'Eating', icon: '🍔', color: '#ef4444' };
    case 'drink':
      return { label: 'Drinking', icon: '🥤', color: '#3b82f6' };
    case 'pee':
      return { label: 'Bathroom', icon: '🚽', color: '#a855f7' };
    case 'poo':
      return { label: 'Bathroom', icon: '💩', color: '#78716c' };
    case 'pee_on_ground':
      return { label: 'Peeing (ground)', icon: '😳', color: '#ef4444' };
    case 'poo_on_ground':
      return { label: 'Pooping (ground)', icon: '😱', color: '#ef4444' };
    case 'bench':
      return { label: 'Resting', icon: '💺', color: '#78716c' };
    case 'social':
      return { label: 'Socializing', icon: '💬', color: '#ec4899' };
    case 'calm':
      return { label: 'Calming down', icon: '🧘', color: '#14b8a6' };
    case 'sleep_on_ground':
      return { label: 'Sleeping (ground)', icon: '😴', color: '#6b7280' };
    case 'talk_to_passenger':
      return { label: 'Chatting', icon: '🗣️', color: '#ec4899' };
    case 'wait':
      return { label: 'Waiting', icon: '⏳', color: '#6b7280' };
    default:
      return { label: action, icon: '❓', color: '#6b7280' };
  }
}

function getZoneName(zone: number): string {
  switch (zone) {
    case -1:
      return 'Outside';
    case 0:
      return 'Landside';
    case 1:
      return 'Airside';
    default:
      return 'Unknown';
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

  const actionInfo = agent.task.active 
    ? getActionInfo(agent.task.action) 
    : { label: 'Idle', icon: '💤', color: '#6b7280' };
  const timeUntilDepart = agent.departAtSec - nowSec;
  const currentNode = nodes[agent.posNode];
  const targetNode = agent.task.active ? nodes[agent.task.targetNode] : null;

  return (
    <div className="card h-full overflow-y-auto">
      {/* Header */}
      <div className="flex items-center justify-between mb-4">
        <h3 className="font-semibold">Agent #{agent.id}</h3>
        <div className="flex items-center gap-2">
          {!agent.arrived && (
            <span className="px-2 py-0.5 bg-gray-500/20 text-gray-400 rounded text-xs">
              Pending
            </span>
          )}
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
          {agent.arrived && !agent.done && (
            <span className="px-2 py-0.5 bg-blue-500/20 text-blue-400 rounded text-xs">
              Active
            </span>
          )}
        </div>
      </div>

      {/* Stage Progress - Subtle indicators */}
      <div className="mb-4 flex items-center justify-between">
        <StageProgress stage={agent.stage} />
        <span className="text-xs text-[var(--text-secondary)]">
          {getZoneName(agent.zone)}
        </span>
      </div>

      {/* Flight Info */}
      <div className="mb-4">
        <h4 className="text-xs font-semibold text-[var(--text-secondary)] uppercase mb-2">
          Flight Info
        </h4>
        <div className="grid grid-cols-2 gap-2 text-sm">
          {!agent.arrived && (
            <div>
              <span className="text-[var(--text-secondary)]">Arrives in:</span>
              <div className="font-mono text-gray-400">
                {formatTime(agent.arrivesAtSec - nowSec)}
              </div>
            </div>
          )}
          <div>
            <span className="text-[var(--text-secondary)]">Departs in:</span>
            {agent.boarded ? (
              <div className="font-mono text-green-400">Boarded ✓</div>
            ) : agent.missed ? (
              <div className="font-mono text-red-400">MISSED</div>
            ) : (
              <div className={`font-mono ${timeUntilDepart < 600 ? 'text-red-400' : (timeUntilDepart < 1200 ? 'text-yellow-400' : '')}`}>
                {formatTime(Math.max(0, timeUntilDepart))}
              </div>
            )}
          </div>
          <div>
            <span className="text-[var(--text-secondary)]">Score:</span>
            <div className={`font-mono ${agent.score >= 0 ? 'text-green-400' : 'text-red-400'}`}>
              {agent.score.toFixed(2)}
            </div>
          </div>
        </div>
      </div>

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
      <div className="mb-4">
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

      {/* Current Task */}
      <div className="p-3 rounded-lg" style={{ backgroundColor: `${actionInfo.color}20` }}>
        <h4 className="text-xs font-semibold text-[var(--text-secondary)] uppercase mb-2">
          Current Action
        </h4>
        <div className="flex items-center gap-2">
          <span className="text-xl">{actionInfo.icon}</span>
          <div className="flex-1">
            <div className="font-medium" style={{ color: actionInfo.color }}>
              {actionInfo.label}
            </div>
            {agent.task.active && (
              <div className="text-xs text-[var(--text-secondary)]">
                {agent.task.remainSec.toFixed(0)}s remaining
                {targetNode && ` • ${targetNode.type.replace('_', ' ')}`}
              </div>
            )}
          </div>
        </div>
        
        {/* Queue & Time Breakdown */}
        {agent.task.active && agent.task.serviceSec > 0 && (
          <div className="mt-3 pt-3 border-t border-[var(--border-color)]">
            <div className="grid grid-cols-2 gap-2 text-xs">
              <div>
                <span className="text-[var(--text-secondary)]">Service time:</span>
                <div className="font-mono">{formatTime(agent.task.serviceSec)}</div>
              </div>
              {agent.task.queueLen > 0 && (
                <>
                  <div>
                    <span className="text-[var(--text-secondary)]">Queue wait:</span>
                    <div className="font-mono text-yellow-400">
                      ~{formatTime(agent.task.queueWaitSec)}
                    </div>
                  </div>
                  <div className="col-span-2">
                    <span className="text-[var(--text-secondary)]">Queue position:</span>
                    <div className="flex items-center gap-1 mt-1">
                      {Array.from({ length: Math.min(agent.task.queueLen, 10) }).map((_, idx) => (
                        <span
                          key={idx}
                          className={`w-4 h-4 rounded-full text-[10px] flex items-center justify-center ${
                            idx < agent.task.queuePos
                              ? 'bg-[var(--text-secondary)]'
                              : idx === agent.task.queuePos
                              ? 'bg-green-500 text-white'
                              : 'bg-[var(--bg-tertiary)]'
                          }`}
                          title={idx === agent.task.queuePos ? 'You' : idx < agent.task.queuePos ? 'Ahead' : 'Behind'}
                        >
                          {idx === agent.task.queuePos ? '✓' : ''}
                        </span>
                      ))}
                      {agent.task.queueLen > 10 && (
                        <span className="text-[var(--text-secondary)]">+{agent.task.queueLen - 10}</span>
                      )}
                    </div>
                    <div className="text-[var(--text-secondary)] mt-1">
                      {agent.task.queuePos === 0 ? (
                        <span className="text-green-400">Being served</span>
                      ) : (
                        <span>{agent.task.queuePos} ahead • {agent.task.queueLen - agent.task.queuePos - 1} behind</span>
                      )}
                    </div>
                  </div>
                </>
              )}
              {agent.task.queueLen === 0 && (
                <div>
                  <span className="text-[var(--text-secondary)]">Queue:</span>
                  <div className="text-green-400">No wait</div>
                </div>
              )}
            </div>
          </div>
        )}
      </div>

    </div>
  );
}
