import { useState } from 'react';
import type { TimelineEntryDTO, NeedsDTO } from '../types';

interface AgentTimelineProps {
  timeline: TimelineEntryDTO[];
  nowSec?: number;
}

const ACTION_INFO: Record<string, { icon: string; color: string; label: string }> = {
  progress: { icon: '🚶', color: '#3b82f6', label: 'Walking' },
  food: { icon: '🍔', color: '#ef4444', label: 'Eating' },
  drink: { icon: '🥤', color: '#3b82f6', label: 'Drinking' },
  pee: { icon: '🚽', color: '#a855f7', label: 'Bathroom' },
  poo: { icon: '💩', color: '#78716c', label: 'Bathroom' },
  pee_on_ground: { icon: '😳', color: '#ef4444', label: 'Pee (ground)' },
  poo_on_ground: { icon: '😱', color: '#ef4444', label: 'Poo (ground)' },
  bench: { icon: '💺', color: '#78716c', label: 'Resting' },
  social: { icon: '💬', color: '#ec4899', label: 'Socializing' },
  calm: { icon: '🧘', color: '#14b8a6', label: 'Calming' },
  sleep_on_ground: { icon: '😴', color: '#6b7280', label: 'Sleeping' },
  talk_to_passenger: { icon: '🗣️', color: '#ec4899', label: 'Chatting' },
  wait: { icon: '⏳', color: '#6b7280', label: 'Waiting' },
  smoke: { icon: '🚬', color: '#9ca3af', label: 'Smoking' },
};

function getActionInfo(action: string): { icon: string; color: string; label: string } {
  return ACTION_INFO[action] || { icon: '❓', color: '#6b7280', label: action };
}

function formatDuration(seconds: number): string {
  if (seconds < 60) {
    return `${Math.round(seconds)}s`;
  }
  const mins = Math.floor(seconds / 60);
  const secs = Math.round(seconds % 60);
  return secs > 0 ? `${mins}m ${secs}s` : `${mins}m`;
}

function formatTime(seconds: number): string {
  const mins = Math.floor(seconds / 60);
  const secs = Math.floor(seconds % 60);
  return `${mins}:${secs.toString().padStart(2, '0')}`;
}

interface NeedMiniBarProps {
  value: number;
  color: string;
}

function NeedMiniBar({ value, color }: NeedMiniBarProps) {
  const percent = Math.min(100, value * 100);
  const isHigh = value > 0.7;
  const isCritical = value > 0.9;
  const barColor = isCritical ? '#ef4444' : isHigh ? '#eab308' : color;
  
  return (
    <div className="h-1.5 w-full bg-[var(--bg-tertiary)] rounded-full overflow-hidden">
      <div
        className="h-full rounded-full"
        style={{ width: `${percent}%`, backgroundColor: barColor }}
      />
    </div>
  );
}

interface NeedsTooltipProps {
  needs: NeedsDTO;
  action: string;
  duration: number;
}

function NeedsTooltip({ needs, action, duration }: NeedsTooltipProps) {
  const info = getActionInfo(action);
  
  const needsList = [
    { key: 'hunger', icon: '🍔', label: 'Hunger', value: needs.hunger, color: '#ef4444' },
    { key: 'thirst', icon: '💧', label: 'Thirst', value: needs.thirst, color: '#3b82f6' },
    { key: 'pee', icon: '🚽', label: 'Pee', value: needs.pee, color: '#a855f7' },
    { key: 'poo', icon: '💩', label: 'Poo', value: needs.poo, color: '#78716c' },
    { key: 'tired', icon: '😴', label: 'Tired', value: needs.tired, color: '#6b7280' },
    { key: 'social', icon: '💬', label: 'Social', value: needs.social, color: '#ec4899' },
    { key: 'panic', icon: '😰', label: 'Panic', value: needs.panic, color: '#ef4444' },
    { key: 'smoke', icon: '🚬', label: 'Smoke', value: needs.smoke, color: '#9ca3af' },
  ];

  return (
    <div className="bg-[var(--bg-secondary)] border border-[var(--border-color)] rounded-lg shadow-xl p-2 min-w-[140px]">
      {/* Action header */}
      <div className="flex items-center gap-1 mb-2 pb-1 border-b border-[var(--border-color)]">
        <span className="text-sm">{info.icon}</span>
        <span className="text-xs font-medium" style={{ color: info.color }}>{info.label}</span>
        <span className="text-[10px] text-[var(--text-secondary)] ml-auto font-mono">
          {formatDuration(duration)}
        </span>
      </div>
      
      {/* Needs grid */}
      <div className="space-y-1">
        {needsList.map((need) => (
          <div key={need.key} className="flex items-center gap-1">
            <span className="text-[10px] w-3">{need.icon}</span>
            <div className="flex-1">
              <NeedMiniBar value={need.value} color={need.color} />
            </div>
            <span className="text-[10px] font-mono text-[var(--text-secondary)] w-7 text-right">
              {Math.round(need.value * 100)}%
            </span>
          </div>
        ))}
      </div>
    </div>
  );
}

export function AgentTimeline({ timeline, nowSec }: AgentTimelineProps) {
  const [hoveredEntry, setHoveredEntry] = useState<{ entry: TimelineEntryDTO; x: number } | null>(null);

  if (!timeline || timeline.length === 0) {
    return (
      <div className="text-center text-[var(--text-secondary)] text-xs py-2">
        No actions recorded yet
      </div>
    );
  }

  // Calculate total time range for visualization
  const minStart = Math.min(...timeline.map((e) => e.startSec));
  const maxEnd = Math.max(...timeline.map((e) => e.startSec + e.durationSec));
  const totalRange = maxEnd - minStart || 1;

  return (
    <div className="space-y-1">
      {/* Timeline bar visualization */}
      <div className="relative h-5 bg-[var(--bg-tertiary)] rounded-md overflow-visible">
        {timeline.map((entry, i) => {
          const info = getActionInfo(entry.action);
          const left = ((entry.startSec - minStart) / totalRange) * 100;
          const width = Math.max(1, (entry.durationSec / totalRange) * 100);
          return (
            <div
              key={i}
              className="absolute h-full cursor-pointer transition-opacity hover:opacity-80"
              style={{
                left: `${left}%`,
                width: `${width}%`,
                backgroundColor: info.color,
              }}
              onMouseEnter={(e) => {
                const rect = e.currentTarget.getBoundingClientRect();
                setHoveredEntry({ entry, x: rect.left + rect.width / 2 });
              }}
              onMouseLeave={() => setHoveredEntry(null)}
            />
          );
        })}
        {nowSec !== undefined && nowSec > minStart && (
          <div
            className="absolute h-full w-0.5 bg-white/50 pointer-events-none"
            style={{ left: `${Math.min(100, ((nowSec - minStart) / totalRange) * 100)}%` }}
          />
        )}
        
        {/* Tooltip */}
        {hoveredEntry && (
          <div
            className="absolute z-50 bottom-full mb-1 transform -translate-x-1/2"
            style={{ left: `${((hoveredEntry.entry.startSec + hoveredEntry.entry.durationSec / 2 - minStart) / totalRange) * 100}%` }}
          >
            <NeedsTooltip
              needs={hoveredEntry.entry.needsAfter}
              action={hoveredEntry.entry.action}
              duration={hoveredEntry.entry.durationSec}
            />
          </div>
        )}
      </div>

      {/* Time markers */}
      <div className="flex justify-between text-[10px] text-[var(--text-secondary)] font-mono">
        <span>{formatTime(minStart)}</span>
        <span>{timeline.length} actions • {formatDuration(maxEnd - minStart)}</span>
        <span>{formatTime(maxEnd)}</span>
      </div>
    </div>
  );
}
