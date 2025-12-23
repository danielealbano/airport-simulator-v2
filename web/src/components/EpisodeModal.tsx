import { useState } from 'react';
import type { EpisodeMessage, AgentDTO } from '../types';
import { AgentModal } from './AgentModal';
import { getActionIcon, getBaseAction } from '../utils/actions';

interface EpisodeModalProps {
  episode: EpisodeMessage;
  onClose: () => void;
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

// Group indexed actions by their base action (e.g., food_0, food_1, food_2 -> food)
function groupActionCounts(actionCounts: Record<string, number>): Record<string, number> {
  const grouped: Record<string, number> = {};
  for (const [action, count] of Object.entries(actionCounts)) {
    const base = getBaseAction(action);
    grouped[base] = (grouped[base] || 0) + count;
  }
  return grouped;
}

function getStageColor(agent: AgentDTO): string {
  if (agent.boarded) return '#22c55e';
  if (agent.missed) return '#ef4444';
  if (agent.done) return '#6b7280';
  switch (agent.stage) {
    case 'to_checkin': return '#8b5cf6';
    case 'to_security': return '#f97316';
    case 'to_gate': return '#06b6d4';
    default: return '#3b82f6';
  }
}

function formatTime(seconds: number): string {
  const mins = Math.floor(seconds / 60);
  const secs = Math.floor(seconds % 60);
  return `${mins}:${secs.toString().padStart(2, '0')}`;
}

function getTimeBufferInfo(agent: AgentDTO): { buffer: number; color: string } | null {
  if (!agent.boarded || agent.boardedAtSec <= 0) return null;
  const buffer = agent.departAtSec - agent.boardedAtSec;
  let color = '#22c55e'; // green - plenty of time
  if (buffer < 300) color = '#ef4444';       // red - less than 5 min
  else if (buffer < 600) color = '#f97316';  // orange - less than 10 min
  else if (buffer < 900) color = '#eab308';  // yellow - less than 15 min
  return { buffer, color };
}

export function EpisodeModal({ episode, onClose }: EpisodeModalProps) {
  const [selectedAgent, setSelectedAgent] = useState<AgentDTO | null>(null);

  const stats = episode.stats;
  const agents = episode.finalAgents || [];
  
  const boarded = agents.filter(a => a.boarded).length;
  const missed = agents.filter(a => a.missed).length;

  if (selectedAgent) {
    return (
      <AgentModal
        agent={selectedAgent}
        onClose={() => setSelectedAgent(null)}
        onBack={() => setSelectedAgent(null)}
      />
    );
  }

  return (
    <div className="fixed inset-0 bg-black/60 flex items-center justify-center z-50 p-4">
      <div className="bg-[var(--bg-secondary)] rounded-lg shadow-xl max-w-2xl w-full max-h-[80vh] overflow-hidden flex flex-col">
        {/* Header */}
        <div className="flex items-center justify-between px-4 py-3 border-b border-[var(--bg-tertiary)]">
          <div className="flex items-center gap-3">
            <h2 className="text-lg font-semibold">Episode #{episode.episode}</h2>
            {episode.isEval ? (
              <span className="text-xs px-2 py-0.5 rounded bg-purple-500/20 text-purple-400 font-medium">
                EVAL
              </span>
            ) : (
              <span className="text-xs px-2 py-0.5 rounded bg-blue-500/20 text-blue-400">
                TRAIN
              </span>
            )}
            <span className="text-xs px-2 py-0.5 rounded bg-[var(--bg-tertiary)] text-[var(--text-secondary)]">
              {episode.phase}
            </span>
            <span
              className={`text-sm font-mono font-bold ${
                episode.return >= 0 ? 'text-green-400' : 'text-red-400'
              }`}
            >
              Return: {episode.return >= 0 ? '+' : ''}{episode.return.toFixed(2)}
            </span>
          </div>
          <button
            onClick={onClose}
            className="text-[var(--text-secondary)] hover:text-[var(--text-primary)] transition-colors text-xl"
          >
            ✕
          </button>
        </div>

        {/* Content */}
        <div className="flex-1 overflow-y-auto p-4 space-y-4">
          {/* Stats Section */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {/* POI Usage */}
            <div className="bg-[var(--bg-tertiary)]/30 rounded-lg p-3">
              <h3 className="text-sm font-semibold text-[var(--text-secondary)] uppercase mb-2">
                POI Usage
              </h3>
              {stats && Object.keys(stats.poiUsage).length > 0 ? (
                <div className="flex flex-wrap gap-2">
                  {Object.entries(stats.poiUsage)
                    .filter(([, count]) => count > 0)
                    .sort(([, a], [, b]) => b - a)
                    .map(([type, count]) => (
                      <div
                        key={type}
                        className="flex items-center gap-1 px-2 py-1 rounded bg-[var(--bg-secondary)]"
                      >
                        <span>{getPOIIcon(type)}</span>
                        <span className="text-sm font-mono">{count}</span>
                        <span className="text-xs text-[var(--text-secondary)]">{type}</span>
                      </div>
                    ))}
                </div>
              ) : (
                <span className="text-sm text-[var(--text-secondary)]">No POI usage recorded</span>
              )}
            </div>

            {/* Action Counts */}
            <div className="bg-[var(--bg-tertiary)]/30 rounded-lg p-3">
              <h3 className="text-sm font-semibold text-[var(--text-secondary)] uppercase mb-2">
                Actions Taken
              </h3>
              {stats && Object.keys(stats.actionCounts).length > 0 ? (
                <div className="flex flex-wrap gap-2">
                  {Object.entries(groupActionCounts(stats.actionCounts))
                    .filter(([, count]) => count > 0)
                    .sort(([, a], [, b]) => b - a)
                    .map(([action, count]) => (
                      <div
                        key={action}
                        className="flex items-center gap-1 px-2 py-1 rounded bg-[var(--bg-secondary)]"
                        title={action}
                      >
                        <span>{getActionIcon(action)}</span>
                        <span className="text-sm font-mono">{count}</span>
                      </div>
                    ))}
                  {/* Queue Abandons */}
                  {(stats?.queueAbandons ?? 0) > 0 && (
                    <div
                      className="flex items-center gap-1 px-2 py-1 rounded bg-[var(--bg-secondary)]"
                      title="Queue Abandons"
                    >
                      <span>🏃</span>
                      <span className="text-sm font-mono">{stats?.queueAbandons}</span>
                    </div>
                  )}
                </div>
              ) : (
                <span className="text-sm text-[var(--text-secondary)]">No actions recorded</span>
              )}
            </div>
          </div>

          {/* Summary */}
          <div className="flex items-center gap-4 text-sm">
            <div className="flex items-center gap-2">
              <span className="text-[var(--text-secondary)]">Agents:</span>
              <span className="font-mono">{agents.length}</span>
            </div>
            <div className="flex items-center gap-2">
              <span className="text-green-400">✓ {boarded}</span>
              <span className="text-red-400">✗ {missed}</span>
            </div>
          </div>

          {/* Final Agents */}
          <div>
            <h3 className="text-sm font-semibold text-[var(--text-secondary)] uppercase mb-2">
              Final Agent States
            </h3>
            {agents.length > 0 ? (
              <div className="flex flex-wrap gap-1">
                {agents.map((agent) => {
                  const color = getStageColor(agent);
                  const bufferInfo = getTimeBufferInfo(agent);
                  return (
                    <button
                      key={agent.id}
                      onClick={() => setSelectedAgent(agent)}
                      className="px-2 py-1.5 rounded bg-[var(--bg-tertiary)] hover:bg-[var(--bg-tertiary)]/80 transition-colors min-w-[180px]"
                      style={{ borderLeft: `3px solid ${color}` }}
                    >
                      <div className="flex items-center gap-2">
                        <span className="text-xs font-mono font-bold" style={{ color }}>
                          #{agent.id}
                        </span>
                        {agent.boarded && <span className="text-xs">✅</span>}
                        {agent.missed && <span className="text-xs">❌</span>}
                        {bufferInfo && (
                          <span className="text-xs font-mono" style={{ color: bufferInfo.color }}>
                            ⏱{formatTime(bufferInfo.buffer)}
                          </span>
                        )}
                        <span
                          className={`text-xs font-mono ml-auto ${
                            agent.score >= 0 ? 'text-green-400' : 'text-red-400'
                          }`}
                        >
                          {agent.score >= 0 ? '+' : ''}{agent.score.toFixed(1)}
                        </span>
                      </div>
                    </button>
                  );
                })}
              </div>
            ) : (
              <span className="text-sm text-[var(--text-secondary)]">No agent data available</span>
            )}
          </div>
        </div>

        {/* Footer */}
        <div className="px-4 py-3 border-t border-[var(--bg-tertiary)] text-xs text-[var(--text-secondary)]">
          Click on any agent to view their final state details
        </div>
      </div>
    </div>
  );
}

