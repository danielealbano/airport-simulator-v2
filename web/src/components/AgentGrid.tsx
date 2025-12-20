import type { AgentDTO } from '../types';
import { getActionIcon } from '../utils/actions';

interface AgentGridProps {
  agents: AgentDTO[];
  selectedAgentId: number | null;
  onSelectAgent: (id: number | null) => void;
}

function getStageIcon(stage: string): string {
  switch (stage) {
    case 'to_checkin': return '🎫';
    case 'to_security': return '🔐';
    case 'to_gate': return '🚪';
    case 'to_plane': return '✈️';
    case 'done': return '✅';
    default: return '❓';
  }
}

function getStageColor(agent: AgentDTO): string {
  if (!agent.arrived) return '#4b5563'; // gray for pending
  if (agent.boarded) return '#22c55e';
  if (agent.missed) return '#ef4444';
  if (agent.done) return '#6b7280';
  switch (agent.stage) {
    case 'to_entrance': return '#9ca3af';
    case 'to_checkin': return '#8b5cf6';
    case 'to_security': return '#f97316';
    case 'to_gate': return '#06b6d4';
    case 'to_plane': return '#84cc16';
    default: return '#3b82f6';
  }
}

export function AgentGrid({ agents, selectedAgentId, onSelectAgent }: AgentGridProps) {
  if (agents.length === 0) {
    return (
      <div className="text-center text-[var(--text-secondary)] py-4">
        No agents yet
      </div>
    );
  }

  return (
    <div className="flex flex-wrap gap-1 content-start">
      {agents.map((agent) => {
        const isSelected = agent.id === selectedAgentId;
        const color = getStageColor(agent);
        const stageIcon = !agent.arrived ? '⏳' : agent.boarded ? '✅' : agent.missed ? '❌' : getStageIcon(agent.stage);
        // Action icon: task active > walking with pending > idle
        const hasPendingAction = agent.walking.pendingAction && agent.walking.pendingAction !== 'none' && agent.walking.pendingAction !== 'unknown';
        const isWalkingWithPending = agent.walking.active && hasPendingAction;
        const actionIcon = !agent.arrived 
          ? '🚗' 
          : agent.task.active 
            ? getActionIcon(agent.task.action) 
            : isWalkingWithPending 
              ? '🚶' 
              : '💤';
        
        return (
          <button
            key={agent.id}
            onClick={() => onSelectAgent(isSelected ? null : agent.id)}
            className={`
              relative px-2 py-1.5 rounded transition-all duration-150 w-[130px]
              ${isSelected 
                ? 'ring-2 ring-white bg-[var(--bg-tertiary)] scale-105 z-10' 
                : 'bg-[var(--bg-secondary)] hover:bg-[var(--bg-tertiary)]'}
              ${agent.done || !agent.arrived ? 'opacity-60' : ''}
            `}
            style={{
              borderLeft: `3px solid ${color}`,
            }}
          >
            <div className="flex items-center gap-1">
              {/* Agent ID */}
              <span className="text-xs font-mono font-bold" style={{ color }}>
                #{agent.id}
              </span>
              
              {/* Icons */}
              <span className="text-xs" title={`Stage: ${agent.stage}`}>
                {stageIcon}
              </span>
              <span className="text-xs" title={`Action: ${agent.task.active ? agent.task.action : isWalkingWithPending ? `walking to ${agent.walking.pendingAction}` : 'idle'}`}>
                {actionIcon}
              </span>
              
              {/* Score */}
              <span 
                className={`text-xs font-mono ml-auto text-right ${agent.score >= 0 ? 'text-green-400' : 'text-red-400'}`}
                title={`Score: ${agent.score.toFixed(2)}`}
              >
                {agent.score >= 0 ? '+' : ''}{agent.score.toFixed(1)}
              </span>
            </div>

            {/* Status badge */}
            {agent.boarded && (
              <div className="absolute -top-0.5 -right-0.5 w-2 h-2 bg-green-500 rounded-full" title="Boarded" />
            )}
            {agent.missed && (
              <div className="absolute -top-0.5 -right-0.5 w-2 h-2 bg-red-500 rounded-full" title="Missed" />
            )}
          </button>
        );
      })}
    </div>
  );
}
