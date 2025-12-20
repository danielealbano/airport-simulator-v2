import { useState } from 'react';
import type { TimelineEntryDTO } from '../types';

interface AgentTimelineProps {
  timeline: TimelineEntryDTO[];
  nowSec?: number;
  maxTimeSec?: number; // Fixed right anchor for stable timeline
}

const ACTION_INFO: Record<string, { icon: string; color: string; label: string }> = {
  // Consumption (warm spectrum)
  food: { icon: '🍔', color: '#ea580c', label: 'Eating' },           // Orange-600 - warm food
  drink: { icon: '🥤', color: '#0891b2', label: 'Drinking' },        // Cyan-600 - water
  // Bathroom (distinct hues)
  pee: { icon: '🚽', color: '#c026d3', label: 'Bathroom' },          // Fuchsia-600 - bathroom
  poo: { icon: '💩', color: '#78350f', label: 'Bathroom' },          // Amber-900 - brown
  pee_on_ground: { icon: '😳', color: '#facc15', label: 'Pee (ground)' },  // Yellow-400 - warning
  poo_on_ground: { icon: '😱', color: '#dc2626', label: 'Poo (ground)' },  // Red-600 - danger
  // Rest/Recovery (purple-blue spectrum)
  bench: { icon: '💺', color: '#7c3aed', label: 'Resting' },         // Violet-600 - restful
  sleep_on_ground: { icon: '😴', color: '#1e3a8a', label: 'Sleeping' }, // Blue-900 - night
  calm: { icon: '🧘', color: '#0f766e', label: 'Calming' },          // Teal-700 - deep calm
  wait: { icon: '⏳', color: '#9ca3af', label: 'Waiting' },          // Gray-400 - neutral
  // Social (pink spectrum)
  social: { icon: '💬', color: '#db2777', label: 'Socializing' },    // Pink-600 - social
  talk_to_passenger: { icon: '🗣️', color: '#f472b6', label: 'Chatting' }, // Pink-400 - lighter chat
  // Vices
  smoke: { icon: '🚬', color: '#a16207', label: 'Smoking' },         // Yellow-700 - tobacco brown
};

// Get checkpoint-specific info for progress actions based on resulting stage
function getProgressInfoByStage(stage?: string): { icon: string; color: string; label: string } {
  switch (stage) {
    case 'to_checkin':
      return { icon: '🚪', color: '#22c55e', label: 'Entered' };          // Completed entrance
    case 'to_security':
      return { icon: '🎫', color: '#a3e635', label: 'Checked-in' };       // Completed checkin
    case 'to_gate':
      return { icon: '🔐', color: '#f59e0b', label: 'Through Security' }; // Completed security
    case 'done':
      return { icon: '🛫', color: '#6366f1', label: 'Boarded' };          // Completed gate/boarding
    default:
      return { icon: '🚶', color: '#3b82f6', label: 'Moving' };           // Walking/no stage change
  }
}

// Get display info for a timeline entry
function getEntryDisplayInfo(entry: TimelineEntryDTO): { icon: string; color: string; label: string } {
  if (entry.action === 'progress') {
    return getProgressInfoByStage(entry.stageAfter);
  }
  return ACTION_INFO[entry.action] || { icon: '❓', color: '#9ca3af', label: entry.action };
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
  entry: TimelineEntryDTO;
}

function NeedsTooltip({ entry }: NeedsTooltipProps) {
  const info = getEntryDisplayInfo(entry);
  const { needsAfter: needs, durationSec: duration, queueWaitSec: queueWait, scoreAfter: score } = entry;
  const serviceTime = duration - queueWait;
  
  const needsList = [
    { key: 'hunger', icon: '🍔', label: 'Hunger', value: needs.hunger, color: '#ea580c' },   // Orange-600
    { key: 'thirst', icon: '💧', label: 'Thirst', value: needs.thirst, color: '#0891b2' },   // Cyan-600
    { key: 'pee', icon: '🚽', label: 'Pee', value: needs.pee, color: '#c026d3' },            // Fuchsia-600
    { key: 'poo', icon: '💩', label: 'Poo', value: needs.poo, color: '#78350f' },            // Amber-900
    { key: 'tired', icon: '😴', label: 'Tired', value: needs.tired, color: '#1e3a8a' },      // Blue-900
    { key: 'social', icon: '💬', label: 'Social', value: needs.social, color: '#db2777' },   // Pink-600
    { key: 'panic', icon: '😰', label: 'Panic', value: needs.panic, color: '#dc2626' },      // Red-600
    { key: 'smoke', icon: '🚬', label: 'Smoke', value: needs.smoke, color: '#a16207' },      // Yellow-700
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
      
      {/* Stage for progress actions */}
      {entry.action === 'progress' && entry.stageAfter && (
        <div className="flex items-center justify-between mb-2 text-[10px]">
          <span className="text-[var(--text-secondary)]">Stage:</span>
          <span className="font-mono text-blue-400 capitalize">
            {entry.stageAfter.replace(/_/g, ' ')}
          </span>
        </div>
      )}
      
      {/* Score */}
      <div className="flex items-center justify-between mb-2 text-[10px]">
        <span className="text-[var(--text-secondary)]">Score:</span>
        <span className={`font-mono font-bold ${score >= 0 ? 'text-green-400' : 'text-red-400'}`}>
          {score >= 0 ? '+' : ''}{score.toFixed(1)}
        </span>
      </div>
      
      {/* Time breakdown */}
      {queueWait > 0 && (
        <div className="flex items-center gap-2 mb-2 text-[10px]">
          <span className="text-[var(--text-secondary)]">
            Queue: <span className="font-mono text-yellow-400">{formatDuration(queueWait)}</span>
          </span>
          <span className="text-[var(--text-secondary)]">
            Service: <span className="font-mono">{formatDuration(serviceTime)}</span>
          </span>
        </div>
      )}
      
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

export function AgentTimeline({ timeline, nowSec, maxTimeSec }: AgentTimelineProps) {
  const [hoveredEntry, setHoveredEntry] = useState<{ entry: TimelineEntryDTO; x: number } | null>(null);

  if (!timeline || timeline.length === 0) {
    return (
      <div className="text-center text-[var(--text-secondary)] text-xs py-2">
        No actions recorded yet
      </div>
    );
  }

  // Fixed scale: start from first action, end at maxTimeSec (fixed anchors)
  const minStart = timeline[0].startSec; // First action start (fixed left anchor)
  const lastActionEnd = Math.max(...timeline.map((e) => e.startSec + e.durationSec));
  // Use maxTimeSec as the fixed right anchor if provided, otherwise fall back to last action end
  const maxEnd = maxTimeSec !== undefined ? maxTimeSec : lastActionEnd;
  const totalRange = maxEnd - minStart || 1;

  // Create diagonal stripe pattern for queue time
  const stripePattern = (color: string) => 
    `repeating-linear-gradient(45deg, ${color}, ${color} 2px, transparent 2px, transparent 6px)`;

  return (
    <div className="space-y-1" style={{ overflow: 'visible' }}>
      {/* Timeline bar visualization */}
      <div className="relative h-5 bg-[var(--bg-tertiary)] rounded-md" style={{ overflow: 'visible' }}>
        {timeline.map((entry, i) => {
          const info = getEntryDisplayInfo(entry);
          const left = ((entry.startSec - minStart) / totalRange) * 100;
          const totalWidth = Math.max(0.5, (entry.durationSec / totalRange) * 100);
          const queueWidth = entry.queueWaitSec > 0 
            ? Math.max(0.5, (entry.queueWaitSec / totalRange) * 100) 
            : 0;
          const serviceWidth = totalWidth - queueWidth;
          
          return (
            <div
              key={i}
              className="absolute h-full cursor-pointer transition-opacity hover:opacity-80"
              style={{
                left: `${left}%`,
                width: `${totalWidth}%`,
              }}
              onMouseEnter={(e) => {
                const rect = e.currentTarget.getBoundingClientRect();
                setHoveredEntry({ entry, x: rect.left + rect.width / 2 });
              }}
              onMouseLeave={() => setHoveredEntry(null)}
            >
              {/* Queue time - diagonal stripes */}
              {queueWidth > 0 && (
                <div
                  className="absolute left-0 h-full"
                  style={{
                    width: `${(queueWidth / totalWidth) * 100}%`,
                    background: stripePattern(info.color),
                    backgroundColor: `${info.color}40`,
                  }}
                />
              )}
              {/* Service time - solid */}
              {serviceWidth > 0 && (
                <div
                  className="absolute h-full"
                  style={{
                    left: `${(queueWidth / totalWidth) * 100}%`,
                    width: `${(serviceWidth / totalWidth) * 100}%`,
                    backgroundColor: info.color,
                  }}
                />
              )}
            </div>
          );
        })}
        {/* Current time marker */}
        {nowSec !== undefined && nowSec > minStart && nowSec <= maxEnd && (
          <div
            className="absolute h-full w-0.5 bg-white/70 pointer-events-none"
            style={{ left: `${((nowSec - minStart) / totalRange) * 100}%` }}
          />
        )}
        
        {/* Tooltip */}
        {hoveredEntry && (
          <div
            className="absolute bottom-full mb-1 transform -translate-x-1/2 pointer-events-none"
            style={{ 
              left: `${((hoveredEntry.entry.startSec + hoveredEntry.entry.durationSec / 2 - minStart) / totalRange) * 100}%`,
              zIndex: 9999,
            }}
          >
            <NeedsTooltip entry={hoveredEntry.entry} />
          </div>
        )}
      </div>

      {/* Time markers */}
      <div className="flex justify-between text-[10px] text-[var(--text-secondary)] font-mono">
        <span>{formatTime(minStart)}</span>
        <span>{timeline.length} actions • {formatDuration(lastActionEnd - minStart)}</span>
        <span>{formatTime(maxEnd)}</span>
      </div>
    </div>
  );
}
