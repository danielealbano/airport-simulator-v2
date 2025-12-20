import { useState } from 'react';
import type { AgentDTO } from '../types';
import { AgentTimeline } from './AgentTimeline';
import { TimelineDebugModal } from './TimelineDebugModal';

interface AgentModalProps {
  agent: AgentDTO;
  onClose: () => void;
  onBack?: () => void;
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
  const mins = Math.floor(seconds / 60);
  const secs = Math.floor(seconds % 60);
  return `${mins}:${secs.toString().padStart(2, '0')}`;
}

function formatFullTime(seconds: number): string {
  const hrs = Math.floor(seconds / 3600);
  const mins = Math.floor((seconds % 3600) / 60);
  const secs = Math.floor(seconds % 60);
  return `${hrs}:${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
}

export function AgentModal({ agent, onClose, onBack }: AgentModalProps) {
  const [showDebug, setShowDebug] = useState(false);
  
  return (
    <div className="fixed inset-0 bg-black/60 flex items-center justify-center z-50 p-4">
      <div className="bg-[var(--bg-secondary)] rounded-lg shadow-xl max-w-2xl w-full max-h-[80vh] flex flex-col overflow-hidden">
        {/* Header */}
        <div className="flex items-center justify-between px-4 py-3 border-b border-[var(--bg-tertiary)] shrink-0">
          <div className="flex items-center gap-3">
            {onBack && (
              <button
                onClick={onBack}
                className="text-[var(--text-secondary)] hover:text-[var(--text-primary)] transition-colors"
              >
                ←
              </button>
            )}
            <h2 className="text-lg font-semibold">Agent #{agent.id}</h2>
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
          </div>
          <button
            onClick={onClose}
            className="text-[var(--text-secondary)] hover:text-[var(--text-primary)] transition-colors text-xl"
          >
            ✕
          </button>
        </div>

        {/* Content - single scrollable container */}
        <div className="flex-1 overflow-y-auto p-4 space-y-4">
          {/* Stage Progress */}
          <div className="flex items-center justify-between">
            <StageProgress stage={agent.stage} />
            <span className="text-xs text-[var(--text-secondary)]">
              {getZoneName(agent.zone)}
            </span>
          </div>

          {/* Score */}
          <div className="flex items-center gap-4">
            <div>
              <span className="text-[var(--text-secondary)] text-sm">Score:</span>
              <span className={`ml-2 font-mono font-bold ${agent.score >= 0 ? 'text-green-400' : 'text-red-400'}`}>
                {agent.score >= 0 ? '+' : ''}{agent.score.toFixed(2)}
              </span>
            </div>
            <div>
              <span className="text-[var(--text-secondary)] text-sm">Stage:</span>
              <span className="ml-2 text-sm capitalize">{agent.stage.replace('_', ' ')}</span>
            </div>
          </div>

          {/* Flight Info */}
          <div className="bg-[var(--bg-tertiary)]/30 rounded-lg p-3">
            <h3 className="text-xs font-semibold text-[var(--text-secondary)] uppercase mb-2">
              Flight Info
            </h3>
            <div className="grid grid-cols-2 gap-2 text-sm">
              <div>
                <span className="text-[var(--text-secondary)]">Flight:</span>
                <span className="ml-2 font-mono">#{agent.flightId}</span>
              </div>
              <div>
                <span className="text-[var(--text-secondary)]">Gate:</span>
                <span className="ml-2 font-mono">#{agent.gateNode}</span>
              </div>
              <div>
                <span className="text-[var(--text-secondary)]">Arrived:</span>
                <span className="ml-2 font-mono">{formatFullTime(agent.arrivesAtSec)}</span>
              </div>
              <div>
                <span className="text-[var(--text-secondary)]">Departs:</span>
                <span className="ml-2 font-mono">{formatFullTime(agent.departAtSec)}</span>
              </div>
            </div>
            {/* Time analysis */}
            <div className="mt-3 pt-3 border-t border-[var(--bg-tertiary)]">
              <div className="grid grid-cols-2 gap-2 text-sm">
                <div>
                  <span className="text-[var(--text-secondary)]">Total time:</span>
                  <span className="ml-2 font-mono">
                    {formatTime(agent.departAtSec - agent.arrivesAtSec)}
                  </span>
                </div>
                {agent.boarded && agent.boardedAtSec > 0 ? (
                  <>
                    <div>
                      <span className="text-[var(--text-secondary)]">Boarded at:</span>
                      <span className="ml-2 font-mono">{formatFullTime(agent.boardedAtSec)}</span>
                    </div>
                    <div>
                      <span className="text-[var(--text-secondary)]">Time used:</span>
                      <span className="ml-2 font-mono">
                        {formatTime(agent.boardedAtSec - agent.arrivesAtSec)}
                      </span>
                    </div>
                    <div>
                      <span className="text-[var(--text-secondary)]">Buffer left:</span>
                      <span
                        className={`ml-2 font-mono font-bold ${
                          agent.departAtSec - agent.boardedAtSec < 300
                            ? 'text-red-400'
                            : agent.departAtSec - agent.boardedAtSec < 600
                            ? 'text-orange-400'
                            : agent.departAtSec - agent.boardedAtSec < 900
                            ? 'text-yellow-400'
                            : 'text-green-400'
                        }`}
                      >
                        {formatTime(agent.departAtSec - agent.boardedAtSec)}
                      </span>
                    </div>
                  </>
                ) : agent.missed ? (
                  <div className="col-span-2">
                    <span className="text-red-400 text-xs">❌ Missed flight</span>
                  </div>
                ) : null}
              </div>
            </div>
          </div>

          {/* Needs */}
          <div>
            <h3 className="text-xs font-semibold text-[var(--text-secondary)] uppercase mb-2">
              Final Needs
            </h3>
            <div className="space-y-2">
              <NeedBar label="Hunger" value={agent.needs.hunger} icon="🍔" color="#f97316" />
              <NeedBar label="Thirst" value={agent.needs.thirst} icon="💧" color="#0891b2" />
              <NeedBar label="Pee" value={agent.needs.pee} icon="🚽" color="#c026d3" />
              <NeedBar label="Poo" value={agent.needs.poo} icon="💩" color="#d97706" />
              <NeedBar label="Tired" value={agent.needs.tired} icon="😴" color="#3b82f6" />
              <NeedBar label="Social" value={agent.needs.social} icon="💬" color="#db2777" />
              <NeedBar label="Panic" value={agent.needs.panic} icon="😰" color="#dc2626" />
              <NeedBar label="Smoke" value={agent.needs.smoke} icon="🚬" color="#64748b" />
            </div>
          </div>

          {/* Action Timeline - now inside scrollable area */}
          {agent.timeline && agent.timeline.length > 0 && (
            <div className="border-t border-[var(--bg-tertiary)] pt-3">
              <div className="flex items-center justify-between mb-2">
                <h3 className="text-xs font-semibold text-[var(--text-secondary)] uppercase">
                  Action Timeline
                </h3>
                <button
                  onClick={() => setShowDebug(true)}
                  className="px-1.5 py-0.5 text-[9px] bg-[var(--bg-tertiary)] hover:bg-[var(--accent-color)] rounded text-[var(--text-secondary)] hover:text-white transition-colors"
                  title="Show debug info"
                >
                  Debug
                </button>
              </div>
              <AgentTimeline timeline={agent.timeline} walkingEvents={agent.walkingEvents} incompleteEvents={agent.incompleteEvents} maxTimeSec={agent.departAtSec} />
            </div>
          )}
        </div>
        
        {/* Debug Modal - use agent's debugLog for historical data (no accumulation) */}
        {showDebug && <TimelineDebugModal agent={agent} debugLog={agent.debugLog || []} onClose={() => setShowDebug(false)} />}
      </div>
    </div>
  );
}


