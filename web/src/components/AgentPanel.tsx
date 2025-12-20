import { useState } from 'react';
import type { AgentDTO, NodeDTO } from '../types';
import { AgentTimeline } from './AgentTimeline';
import { TimelineDebugModal } from './TimelineDebugModal';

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
    <div className="flex items-center gap-1">
      <span className="text-xs w-4" title={label}>{icon}</span>
      <div className="flex-1 h-1.5 bg-[var(--bg-tertiary)] rounded-full overflow-hidden">
        <div
          className="h-full transition-all duration-200 rounded-full"
          style={{
            width: `${percent}%`,
            backgroundColor: isCritical ? '#ef4444' : (isHigh ? '#eab308' : color),
          }}
        />
      </div>
      <span className={`text-[10px] font-mono w-6 text-right ${isHigh ? (isCritical ? 'text-red-400' : 'text-yellow-400') : 'text-[var(--text-secondary)]'}`}>
        {(value * 100).toFixed(0)}%
      </span>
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
    <div className="flex items-center gap-2">
      {stages.map((s, i) => {
        const isDone = s.doneAfter.includes(stage);
        return (
          <div key={s.key} className="flex items-center gap-1">
            <span
              className={`text-sm transition-opacity ${isDone ? 'opacity-100' : 'opacity-30 grayscale'}`}
              title={`${s.label}: ${isDone ? 'Done' : 'Pending'}`}
            >
              {s.icon}
            </span>
            {i < stages.length - 1 && (
              <span className={`text-[10px] ${isDone ? 'text-green-400' : 'text-[var(--text-secondary)] opacity-30'}`}>→</span>
            )}
          </div>
        );
      })}
    </div>
  );
}

// Get checkpoint-specific info for progress actions based on stage
function getProgressInfoByStage(stage: string): { label: string; icon: string; color: string } {
  switch (stage) {
    case 'to_entrance':
      return { label: 'Entering', icon: '🚪', color: '#22c55e' };    // Green-500
    case 'to_checkin':
      return { label: 'Check-in', icon: '🎫', color: '#a3e635' };    // Lime-400
    case 'to_security':
      return { label: 'Security', icon: '🔐', color: '#f59e0b' };    // Amber-500
    case 'to_gate':
      return { label: 'At Gate', icon: '🛫', color: '#6366f1' };     // Indigo-500
    default:
      return { label: 'Moving', icon: '🚶', color: '#3b82f6' };      // Blue-500
  }
}

function getActionInfo(action: string, stage?: string): { label: string; icon: string; color: string } {
  if (action === 'progress') {
    return getProgressInfoByStage(stage || '');
  }
  switch (action) {
    case 'food':
      return { label: 'Eating', icon: '🍔', color: '#ea580c' };           // Orange-600
    case 'drink':
      return { label: 'Drinking', icon: '🥤', color: '#0891b2' };         // Cyan-600
    case 'pee':
      return { label: 'Bathroom', icon: '🚽', color: '#c026d3' };         // Fuchsia-600
    case 'poo':
      return { label: 'Bathroom', icon: '💩', color: '#78350f' };         // Amber-900
    case 'pee_on_ground':
      return { label: 'Peeing (ground)', icon: '😳', color: '#facc15' };  // Yellow-400
    case 'poo_on_ground':
      return { label: 'Pooping (ground)', icon: '😱', color: '#dc2626' }; // Red-600
    case 'bench':
      return { label: 'Resting', icon: '💺', color: '#7c3aed' };          // Violet-600
    case 'social':
      return { label: 'Socializing', icon: '💬', color: '#db2777' };      // Pink-600
    case 'calm':
      return { label: 'Calming down', icon: '🧘', color: '#0f766e' };     // Teal-700
    case 'sleep_on_ground':
      return { label: 'Sleeping (ground)', icon: '😴', color: '#1e3a8a' }; // Blue-900
    case 'talk_to_passenger':
      return { label: 'Chatting', icon: '🗣️', color: '#f472b6' };         // Pink-400
    case 'wait':
      return { label: 'Waiting', icon: '⏳', color: '#9ca3af' };          // Gray-400
    case 'smoke':
      return { label: 'Smoking', icon: '🚬', color: '#a16207' };          // Yellow-700
    default:
      return { label: action, icon: '❓', color: '#9ca3af' };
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

function formatNodeType(type: string): string {
  switch (type) {
    case 'security_entry':
    case 'security_exit':
      return 'Security';
    default:
      return type.replace('_', ' ');
  }
}

function formatTime(seconds: number): string {
  const mins = Math.floor(Math.abs(seconds) / 60);
  const secs = Math.floor(Math.abs(seconds) % 60);
  const sign = seconds < 0 ? '-' : '';
  return `${sign}${mins}:${secs.toString().padStart(2, '0')}`;
}

export function AgentPanel({ agent, nodes, nowSec }: AgentPanelProps) {
  const [showDebug, setShowDebug] = useState(false);
  
  if (!agent) {
    return (
      <div className="h-full flex items-center justify-center text-[var(--text-secondary)]">
        <div className="text-center">
          <div className="text-3xl mb-1">👤</div>
          <p className="text-xs">Select an agent</p>
        </div>
      </div>
    );
  }

  const actionInfo = agent.task.active 
    ? getActionInfo(agent.task.action, agent.stage) 
    : { label: 'Idle', icon: '💤', color: '#9ca3af' };
  const timeUntilDepart = agent.departAtSec - nowSec;
  const currentNode = nodes[agent.posNode];

  return (
    <div className="h-full flex gap-3">
      {/* Column 1: General Info */}
      <div className="w-64 shrink-0 flex flex-col">
        {/* Header */}
        <div className="flex items-center justify-between mb-2">
          <div className="flex items-center gap-2">
            <h3 className="font-semibold text-sm">Agent #{agent.id}</h3>
            <span className={`font-mono text-xs ${agent.score >= 0 ? 'text-green-400' : 'text-red-400'}`}>
              {agent.score >= 0 ? '+' : ''}{agent.score.toFixed(1)}
            </span>
          </div>
          <div className="flex items-center gap-1">
            {!agent.arrived && (
              <span className="px-1.5 py-0.5 bg-gray-500/20 text-gray-400 rounded text-[10px]">Pending</span>
            )}
            {agent.boarded && (
              <span className="px-1.5 py-0.5 bg-green-500/20 text-green-400 rounded text-[10px]">Boarded</span>
            )}
            {agent.missed && (
              <span className="px-1.5 py-0.5 bg-red-500/20 text-red-400 rounded text-[10px]">Missed</span>
            )}
            {agent.arrived && !agent.done && (
              <span className="px-1.5 py-0.5 bg-blue-500/20 text-blue-400 rounded text-[10px]">Active</span>
            )}
          </div>
        </div>

        {/* Stage & Zone */}
        <div className="flex items-center justify-between mb-2">
          <StageProgress stage={agent.stage} />
          <span className="text-[10px] text-[var(--text-secondary)]">{getZoneName(agent.zone)}</span>
        </div>

        {/* Flight & Location row */}
        <div className="flex items-center gap-3 text-[10px] text-[var(--text-secondary)] mb-2">
          <span>
            Departs:{' '}
            {agent.boarded ? (
              <span className="font-mono text-green-400">✓</span>
            ) : agent.missed ? (
              <span className="font-mono text-red-400">MISSED</span>
            ) : (
              <span className={`font-mono ${timeUntilDepart < 600 ? 'text-red-400' : (timeUntilDepart < 1200 ? 'text-yellow-400' : '')}`}>
                {formatTime(Math.max(0, timeUntilDepart))}
              </span>
            )}
          </span>
          {currentNode && (
            <span>
              At: <span className="capitalize">{formatNodeType(currentNode.type)}</span>
            </span>
          )}
        </div>

        {/* Needs - Compact grid */}
        <div className="flex-1 grid grid-cols-2 gap-x-2 gap-y-0.5 content-start">
          <NeedBar label="Hunger" value={agent.needs.hunger} icon="🍔" color="#ea580c" />
          <NeedBar label="Thirst" value={agent.needs.thirst} icon="💧" color="#0891b2" />
          <NeedBar label="Pee" value={agent.needs.pee} icon="🚽" color="#c026d3" />
          <NeedBar label="Poo" value={agent.needs.poo} icon="💩" color="#78350f" />
          <NeedBar label="Tired" value={agent.needs.tired} icon="😴" color="#1e3a8a" />
          <NeedBar label="Social" value={agent.needs.social} icon="💬" color="#db2777" />
          <NeedBar label="Panic" value={agent.needs.panic} icon="😰" color="#dc2626" />
          <NeedBar label="Smoke" value={agent.needs.smoke} icon="🚬" color="#a16207" />
        </div>
      </div>

      {/* Column 2: Current Action (row) + Timeline (below) */}
      <div className="flex-1 min-w-0 flex flex-col gap-2" style={{ overflow: 'visible' }}>
        {/* Current Action - Horizontal row */}
        <div className="flex items-center gap-3 px-2 py-1.5 rounded-lg" style={{ backgroundColor: `${actionInfo.color}20` }}>
          {/* Icon + Label + Time */}
          <span className="text-lg">{actionInfo.icon}</span>
          <span className="font-medium text-sm" style={{ color: actionInfo.color }}>
            {actionInfo.label}
          </span>
          {agent.task.active && (
            <span className="text-[10px] font-mono text-[var(--text-secondary)]">
              {Math.round(agent.task.remainSec)}s
            </span>
          )}
          
          {/* Service & Queue times */}
          {agent.task.active && (agent.task.serviceSec > 0 || agent.task.queueLen > 0) && (
            <div className="flex items-center gap-3 text-[10px] text-[var(--text-secondary)] ml-2 border-l border-[var(--border-color)] pl-3">
              {agent.task.serviceSec > 0 && (
                <span>Service: <span className="font-mono">{Math.round(agent.task.serviceSec)}s</span></span>
              )}
              {agent.task.queueLen > 0 && (
                <span>Wait: <span className="font-mono text-yellow-400">~{Math.round(agent.task.queueWaitSec)}s</span></span>
              )}
            </div>
          )}
          
          {/* Queue visualization */}
          {agent.task.active && agent.task.queueLen > 0 && (
            <div className="flex items-center gap-0.5 ml-auto">
              {/* People ahead */}
              {agent.task.queuePos > 0 && (
                <>
                  {agent.task.queuePos <= 6 ? (
                    Array.from({ length: agent.task.queuePos }).map((_, idx) => (
                      <span key={`ahead-${idx}`} className="w-2.5 h-2.5 rounded-full bg-[var(--text-secondary)]" />
                    ))
                  ) : (
                    <>
                      <span className="text-[9px] font-mono text-[var(--text-secondary)]">{agent.task.queuePos}</span>
                      <span className="w-2.5 h-2.5 rounded-full bg-[var(--text-secondary)]" />
                    </>
                  )}
                </>
              )}
              {/* Current agent */}
              <span className="w-3 h-3 rounded-full bg-green-500 flex items-center justify-center text-[8px] text-white font-bold">✓</span>
              {/* People behind */}
              {agent.task.queueLen - agent.task.queuePos - 1 > 0 && (
                <>
                  {agent.task.queueLen - agent.task.queuePos - 1 <= 6 ? (
                    Array.from({ length: agent.task.queueLen - agent.task.queuePos - 1 }).map((_, idx) => (
                      <span key={`behind-${idx}`} className="w-2.5 h-2.5 rounded-full bg-[var(--bg-tertiary)]" />
                    ))
                  ) : (
                    <>
                      <span className="w-2.5 h-2.5 rounded-full bg-[var(--bg-tertiary)]" />
                      <span className="text-[9px] font-mono text-[var(--text-secondary)]">{agent.task.queueLen - agent.task.queuePos - 1}</span>
                    </>
                  )}
                </>
              )}
            </div>
          )}
        </div>

        {/* Timeline */}
        <div className="flex-1 min-h-0" style={{ overflow: 'visible' }}>
          <div className="flex items-center justify-between mb-1">
            <h4 className="text-[10px] font-semibold text-[var(--text-secondary)] uppercase">Timeline</h4>
            <button
              onClick={() => setShowDebug(true)}
              className="px-1.5 py-0.5 text-[9px] bg-[var(--bg-tertiary)] hover:bg-[var(--accent-color)] rounded text-[var(--text-secondary)] hover:text-white transition-colors"
              title="Show debug info"
            >
              Debug
            </button>
          </div>
          {agent.timeline && agent.timeline.length > 0 ? (
            <AgentTimeline 
              timeline={agent.timeline}
              nowSec={nowSec} 
              maxTimeSec={agent.departAtSec} 
            />
          ) : (
            <div className="text-center text-[var(--text-secondary)] text-xs py-2">
              No actions yet
            </div>
          )}
        </div>
      </div>
      
      {/* Debug Modal */}
      {showDebug && <TimelineDebugModal agent={agent} onClose={() => setShowDebug(false)} />}
    </div>
  );
}
