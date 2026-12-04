import { useState } from 'react';
import type { TimelineEntryDTO, IncompleteEventDTO, WalkingEventDTO, NeedsDTO, TaskDTO } from '../types';
import { getActionDisplayInfo, getActionIndex, getProgressInfoByStage } from '../utils/actions';
import { ScoreChart } from './ScoreChart';

interface AgentTimelineProps {
  timeline: TimelineEntryDTO[];
  walkingEvents?: WalkingEventDTO[];
  incompleteEvents?: IncompleteEventDTO[];
  currentTask?: TaskDTO; // Current in-progress task
  nowSec?: number;
  maxTimeSec?: number; // Fixed right anchor for stable timeline
  onHoverNode?: (nodeId: number | null) => void; // Callback when hovering action to show on map
}

// Get display info for a timeline entry (handles stage progression and indexed actions)
function getEntryDisplayInfo(entry: TimelineEntryDTO): { icon: string; color: string; label: string } {
  // Handle stage progression actions
  if (entry.action === 'enter_airport' || entry.action === 'checkin' || 
      entry.action === 'security_entry' || entry.action === 'board') {
    return getProgressInfoByStage(entry.stageAfter);
  }
  return getActionDisplayInfo(entry.action);
}

function formatDuration(seconds: number): string {
  if (seconds < 60) {
    return `${Math.round(seconds)}s`;
  }
  const mins = Math.floor(seconds / 60);
  const secs = Math.round(seconds % 60);
  return secs > 0 ? `${mins}m ${secs}s` : `${mins}m`;
}

// Zone colors based on stage - matches MapView zone colors
const ZONE_COLORS: Record<string, { color: string; label: string }> = {
  to_entrance: { color: '#9ca3af', label: 'Outside' },     // gray
  to_checkin: { color: '#3b82f6', label: 'Landside' },     // blue
  to_security: { color: '#3b82f6', label: 'Landside' },    // blue
  to_gate: { color: '#22c55e', label: 'Airside' },         // green
  done: { color: '#a855f7', label: 'Boarded' },            // purple
};

function getZoneInfo(stage: string): { color: string; label: string } {
  return ZONE_COLORS[stage] || { color: '#6b7280', label: 'Unknown' };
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

// Reusable needs list for tooltips
const NEEDS_CONFIG = [
  { key: 'hunger', icon: '🍔', label: 'Hunger', color: '#f97316' },   // Orange-500
  { key: 'thirst', icon: '💧', label: 'Thirst', color: '#0891b2' },   // Cyan-600
  { key: 'pee', icon: '🚽', label: 'Pee', color: '#c026d3' },            // Fuchsia-600
  { key: 'poo', icon: '💩', label: 'Poo', color: '#d97706' },            // Amber-600
  { key: 'tired', icon: '😴', label: 'Tired', color: '#3b82f6' },      // Blue-500
  { key: 'social', icon: '💬', label: 'Social', color: '#db2777' },   // Pink-600
  { key: 'panic', icon: '😰', label: 'Panic', color: '#dc2626' },      // Red-600
  { key: 'smoke', icon: '🚬', label: 'Smoke', color: '#64748b' },      // Slate-500
] as const;

interface NeedsBarsProps {
  needs: NeedsDTO;
}

function NeedsBars({ needs }: NeedsBarsProps) {
  return (
    <div className="space-y-1">
      {NEEDS_CONFIG.map((cfg) => {
        const value = needs[cfg.key as keyof NeedsDTO] as number;
        return (
          <div key={cfg.key} className="flex items-center gap-1">
            <span className="text-[10px] w-3">{cfg.icon}</span>
            <div className="flex-1">
              <NeedMiniBar value={value} color={cfg.color} />
            </div>
            <span className="text-[10px] font-mono text-[var(--text-secondary)] w-7 text-right">
              {Math.round(value * 100)}%
            </span>
          </div>
        );
      })}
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
    { key: 'hunger', icon: '🍔', label: 'Hunger', value: needs.hunger, color: '#f97316' },   // Orange-500
    { key: 'thirst', icon: '💧', label: 'Thirst', value: needs.thirst, color: '#0891b2' },   // Cyan-600
    { key: 'pee', icon: '🚽', label: 'Pee', value: needs.pee, color: '#c026d3' },            // Fuchsia-600
    { key: 'poo', icon: '💩', label: 'Poo', value: needs.poo, color: '#d97706' },            // Amber-600
    { key: 'tired', icon: '😴', label: 'Tired', value: needs.tired, color: '#3b82f6' },      // Blue-500
    { key: 'social', icon: '💬', label: 'Social', value: needs.social, color: '#db2777' },   // Pink-600
    { key: 'panic', icon: '😰', label: 'Panic', value: needs.panic, color: '#dc2626' },      // Red-600
    { key: 'smoke', icon: '🚬', label: 'Smoke', value: needs.smoke, color: '#64748b' },      // Slate-500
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
      
      {/* Stage for progression actions */}
      {['enter_airport', 'checkin', 'security_entry', 'board'].includes(entry.action) && entry.stageAfter && (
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

export function AgentTimeline({ timeline, walkingEvents, incompleteEvents, currentTask, nowSec, maxTimeSec, onHoverNode }: AgentTimelineProps) {
  const [hoveredEntry, setHoveredEntry] = useState<{ entry: TimelineEntryDTO; x: number } | null>(null);
  const [hoveredIncomplete, setHoveredIncomplete] = useState<{ event: IncompleteEventDTO; x: number } | null>(null);
  const [hoveredWalking, setHoveredWalking] = useState<{ event: WalkingEventDTO; x: number } | null>(null);
  const [hoveredIncident, setHoveredIncident] = useState<{ entry: TimelineEntryDTO; x: number } | null>(null);
  const [hoveredInProgress, setHoveredInProgress] = useState<boolean>(false);
  
  // Separate incidents from regular timeline entries
  const incidents = timeline.filter((e) => e.isIncident);
  const regularTimeline = timeline.filter((e) => !e.isIncident);

  // Detect if agent is done (boarded) by checking last timeline entry's stageAfter
  const lastTimelineEntry = regularTimeline[regularTimeline.length - 1];
  const isAgentDone = lastTimelineEntry?.stageAfter === 'done';
  const agentEndTime = isAgentDone ? lastTimelineEntry.startSec + lastTimelineEntry.durationSec : undefined;
  
  // Effective "now" time - if agent is done, don't extend past their final action
  const effectiveNowSec = isAgentDone && agentEndTime !== undefined ? agentEndTime : nowSec;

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
    <div className="flex flex-col gap-1" style={{ overflow: 'visible' }}>
      {/* Timeline bar visualization */}
      <div className="relative h-5 bg-[var(--bg-tertiary)] rounded-md shrink-0" style={{ overflow: 'visible' }}>
        {/* Walking segments (light solid background, rendered behind actions) */}
        {walkingEvents && walkingEvents.map((walkEvent, i) => {
          const info = getActionDisplayInfo(walkEvent.action);
          const walkEnd = walkEvent.endSec > 0 ? walkEvent.endSec : (effectiveNowSec ?? walkEvent.startSec);
          const left = ((walkEvent.startSec - minStart) / totalRange) * 100;
          const width = Math.max(0.5, ((walkEnd - walkEvent.startSec) / totalRange) * 100);
          
          return (
            <div
              key={`walk-${i}`}
              className="absolute h-full cursor-pointer transition-opacity hover:opacity-90"
              style={{
                left: `${left}%`,
                width: `${width}%`,
                zIndex: 0,
                backgroundColor: `${info.color}18`, // Very light solid background
                borderRadius: '2px',
              }}
              onMouseEnter={(e) => {
                const rect = e.currentTarget.getBoundingClientRect();
                setHoveredWalking({ event: walkEvent, x: rect.left + rect.width / 2 });
                onHoverNode?.(walkEvent.targetNode);
              }}
              onMouseLeave={() => {
                setHoveredWalking(null);
                onHoverNode?.(null);
              }}
            />
          );
        })}
        
        {/* Completed actions (excluding incidents) */}
        {regularTimeline.map((entry, i) => {
          const info = getEntryDisplayInfo(entry);
          const left = ((entry.startSec - minStart) / totalRange) * 100;
          const totalWidth = Math.max(0.5, (entry.durationSec / totalRange) * 100);
          const queueWidth = entry.queueWaitSec > 0 
            ? Math.max(0.5, (entry.queueWaitSec / totalRange) * 100) 
            : 0;
          const serviceWidth = totalWidth - queueWidth;
          
          // Stage progression actions (instant transitions) should render on top
          const isStageAction = ['enter_airport', 'checkin', 'security_entry', 'board'].includes(entry.action);
          const zIndex = isStageAction ? 10 : 1;
          const minWidth = isStageAction ? 0.3 : 0.5; // Thin markers for milestones
          const actualWidth = Math.max(minWidth, (entry.durationSec / totalRange) * 100);
          
          return (
            <div
              key={i}
              className="absolute h-full cursor-pointer transition-opacity hover:opacity-80"
              style={{
                left: `${left}%`,
                width: `${actualWidth}%`,
                zIndex,
              }}
              onMouseEnter={(e) => {
                const rect = e.currentTarget.getBoundingClientRect();
                setHoveredEntry({ entry, x: rect.left + rect.width / 2 });
                onHoverNode?.(entry.targetNode);
              }}
              onMouseLeave={() => {
                setHoveredEntry(null);
                onHoverNode?.(null);
              }}
            >
              {/* Stage milestone - full colored block with white left accent */}
              {isStageAction ? (
                <>
                  <div className="absolute inset-0" style={{ backgroundColor: info.color }} />
                  <div className="absolute left-0 h-full w-0.5" style={{ backgroundColor: '#fff' }} />
                </>
              ) : (
                <>
                  {/* Queue time - diagonal stripes */}
                  {queueWidth > 0 && (
                    <div
                      className="absolute left-0 h-full"
                      style={{
                        width: `${(queueWidth / actualWidth) * 100}%`,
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
                        left: `${(queueWidth / actualWidth) * 100}%`,
                        width: `${(serviceWidth / actualWidth) * 100}%`,
                        backgroundColor: info.color,
                      }}
                    />
                  )}
                </>
              )}
            </div>
          );
        })}
        {/* Incomplete events (abandonments and failures) - rendered as duration bars */}
        {incompleteEvents && incompleteEvents.map((event, i) => {
          const icon = event.reason === 'abandoned' ? '🚫' : event.reason === 'incident' ? '⚠️' : '⛔';
          // Use action color instead of reason-based color
          const info = getActionDisplayInfo(event.action);
          const color = info.color;
          
          // Calculate bar dimensions from waitedSec duration
          const eventStart = event.atSec - event.waitedSec;
          const eventEnd = event.atSec;
          const hasWaitTime = event.waitedSec > 0;
          
          // Bar position and width
          const left = ((eventStart - minStart) / totalRange) * 100;
          const width = hasWaitTime ? Math.max(0.5, ((eventEnd - eventStart) / totalRange) * 100) : 0.5;
          
          return (
            <div
              key={`incomplete-${i}`}
              className="absolute h-full cursor-pointer"
              style={{
                left: `${left}%`,
                width: `${width}%`,
                zIndex: 15,
              }}
              onMouseEnter={(e) => {
                const rect = e.currentTarget.getBoundingClientRect();
                setHoveredIncomplete({ event, x: rect.left + rect.width / 2 });
                onHoverNode?.(event.targetNode);
              }}
              onMouseLeave={() => {
                setHoveredIncomplete(null);
                onHoverNode?.(null);
              }}
            >
              {/* Duration bar with dashed pattern */}
              {hasWaitTime && (
                <div 
                  className="absolute inset-0 rounded"
                  style={{ 
                    background: `repeating-linear-gradient(45deg, ${color}40, ${color}40 2px, transparent 2px, transparent 6px)`,
                    backgroundColor: `${color}20`,
                    border: `1px dashed ${color}`,
                  }}
                />
              )}
              {/* End marker (failure point) */}
              <div 
                className="absolute right-0 h-full w-1 rounded-r"
                style={{ backgroundColor: color }}
              />
              {/* Icon at failure point */}
              <span className="text-[8px] absolute -top-3 right-0 transform translate-x-1/2">{icon}</span>
            </div>
          );
        })}
        
        {/* Incident markers (pee/poo accident, collapse) */}
        {incidents.map((entry, i) => {
          const left = ((entry.startSec - minStart) / totalRange) * 100;
          const info = getActionDisplayInfo(entry.action);
          
          return (
            <div
              key={`incident-${i}`}
              className="absolute flex items-center justify-center cursor-pointer transition-transform hover:scale-125"
              style={{
                left: `${left}%`,
                transform: 'translateX(-50%)',
                top: '-2px',
                bottom: '-2px',
                zIndex: 25,
              }}
              onMouseEnter={(e) => {
                const rect = e.currentTarget.getBoundingClientRect();
                setHoveredIncident({ entry, x: rect.left + rect.width / 2 });
                onHoverNode?.(entry.targetNode);
              }}
              onMouseLeave={() => {
                setHoveredIncident(null);
                onHoverNode?.(null);
              }}
            >
              {/* Vertical line marker */}
              <div 
                className="absolute h-full w-1 rounded"
                style={{ backgroundColor: info.color }}
              />
              {/* Icon on top */}
              <span className="text-[10px] absolute -top-3">{info.icon}</span>
            </div>
          );
        })}
        
        {/* In-progress task bar (pulsing animation) */}
        {currentTask && currentTask.active && effectiveNowSec !== undefined && !isAgentDone && (() => {
          const info = getActionDisplayInfo(currentTask.action);
          const taskStart = currentTask.startedAtSec;
          const taskEnd = effectiveNowSec;
          const left = ((taskStart - minStart) / totalRange) * 100;
          const width = Math.max(0.5, ((taskEnd - taskStart) / totalRange) * 100);
          const elapsedSec = taskEnd - taskStart;
          const queueWait = currentTask.queueWaitSec;
          const inQueuePhase = queueWait > 0 && elapsedSec < queueWait;
          
          return (
            <div
              key="in-progress-task"
              className="absolute h-full cursor-pointer"
              style={{
                left: `${left}%`,
                width: `${width}%`,
                zIndex: 5,
              }}
              onMouseEnter={() => {
                setHoveredInProgress(true);
                onHoverNode?.(currentTask.targetNode);
              }}
              onMouseLeave={() => {
                setHoveredInProgress(false);
                onHoverNode?.(null);
              }}
            >
              {/* Pulsing bar background */}
              <div
                className="absolute inset-0 animate-pulse"
                style={{
                  backgroundColor: inQueuePhase ? `${info.color}60` : info.color,
                  backgroundImage: inQueuePhase 
                    ? `repeating-linear-gradient(45deg, ${info.color}, ${info.color} 2px, transparent 2px, transparent 6px)`
                    : 'none',
                  borderRadius: '2px',
                  opacity: 0.8,
                }}
              />
              {/* Right edge indicator (growing edge) */}
              <div
                className="absolute right-0 h-full w-1 animate-pulse"
                style={{ backgroundColor: '#fff', opacity: 0.6 }}
              />
            </div>
          );
        })()}
        
        {/* In-progress task tooltip */}
        {hoveredInProgress && currentTask && currentTask.active && effectiveNowSec !== undefined && (() => {
          const info = getActionDisplayInfo(currentTask.action);
          const taskStart = currentTask.startedAtSec;
          const taskEnd = effectiveNowSec;
          const elapsedSec = taskEnd - taskStart;
          const centerSec = (taskStart + taskEnd) / 2;
          const leftPercent = ((centerSec - minStart) / totalRange) * 100;
          const clampedLeft = Math.max(0, Math.min(100, leftPercent));
          const translateX = -clampedLeft;
          
          return (
            <div
              className="absolute bottom-full mb-1 pointer-events-none"
              style={{ 
                left: `${clampedLeft}%`,
                transform: `translateX(${translateX}%)`,
                zIndex: 9999,
              }}
            >
              <div className="bg-[var(--bg-secondary)] border border-[var(--border-color)] rounded-lg shadow-xl p-2 min-w-[140px]">
                <div className="flex items-center gap-1 mb-1 pb-1 border-b border-[var(--border-color)]">
                  <span className="text-sm animate-pulse">⏳</span>
                  <span className="text-xs font-medium text-yellow-400">In Progress</span>
                </div>
                <div className="flex items-center gap-1 text-xs mb-1">
                  <span>{info.icon}</span>
                  <span style={{ color: info.color }}>{info.label}</span>
                  <span className="text-[10px] text-[var(--text-secondary)]">@{currentTask.targetNode}</span>
                </div>
                <div className="text-[10px] text-[var(--text-secondary)] mb-1">
                  Elapsed: {formatDuration(elapsedSec)}
                </div>
                {currentTask.queuePos > 0 && (
                  <div className="text-[10px] text-yellow-400 mb-1">
                    Queue position: #{currentTask.queuePos} of {currentTask.queueLen}
                  </div>
                )}
                {currentTask.remainSec > 0 && (
                  <div className="text-[10px] text-[var(--text-secondary)]">
                    ~{formatDuration(currentTask.remainSec)} remaining
                  </div>
                )}
              </div>
            </div>
          );
        })()}
        
        {/* Current time marker */}
        {effectiveNowSec !== undefined && effectiveNowSec > minStart && effectiveNowSec <= maxEnd && (
          <div
            className="absolute h-full w-0.5 bg-white/70 pointer-events-none"
            style={{ left: `${((effectiveNowSec - minStart) / totalRange) * 100}%` }}
          />
        )}
        
        {/* Incomplete event tooltip */}
        {hoveredIncomplete && (() => {
          const leftPercent = ((hoveredIncomplete.event.atSec - minStart) / totalRange) * 100;
          const clampedLeft = Math.max(0, Math.min(100, leftPercent));
          const translateX = -clampedLeft;
          const event = hoveredIncomplete.event;
          const info = getActionDisplayInfo(event.action);
          
          const reasonIcon = event.reason === 'abandoned' ? '🚫' : event.reason === 'incident' ? '⚠️' : '⛔';
          const reasonColor = event.reason === 'abandoned' ? '#f97316' : event.reason === 'incident' ? '#facc15' : '#ef4444';
          const reasonLabel = event.reason === 'abandoned' ? 'Abandoned' : event.reason === 'incident' ? 'Interrupted' : 'Queue Full';
          
          return (
            <div
              className="absolute bottom-full mb-1 pointer-events-none"
              style={{ 
                left: `${clampedLeft}%`,
                transform: `translateX(${translateX}%)`,
                zIndex: 9999,
              }}
            >
              <div className="bg-[var(--bg-secondary)] border border-[var(--border-color)] rounded-lg shadow-xl p-2 min-w-[140px]">
                <div className="flex items-center gap-1 mb-1 pb-1 border-b border-[var(--border-color)]">
                  <span className="text-sm">{reasonIcon}</span>
                  <span className="text-xs font-medium" style={{ color: reasonColor }}>
                    {reasonLabel}
                  </span>
                </div>
                <div className="flex items-center gap-1 text-xs text-[var(--text-secondary)] mb-1">
                  <span>{info.icon}</span>
                  <span>{info.label}</span>
                  <span className="text-[10px]">@{event.targetNode}</span>
                </div>
                {(event.reason === 'abandoned' || event.reason === 'incident') && event.waitedSec > 0 && (
                  <div className="text-[10px] text-[var(--text-secondary)] mb-2">
                    Waited: {event.waitedSec.toFixed(0)}s
                  </div>
                )}
                {event.needsAt && <NeedsBars needs={event.needsAt} />}
              </div>
            </div>
          );
        })()}
        
        {/* Walking event tooltip */}
        {hoveredWalking && (() => {
          const walkEnd = hoveredWalking.event.endSec > 0 ? hoveredWalking.event.endSec : (effectiveNowSec ?? hoveredWalking.event.startSec);
          const centerSec = (hoveredWalking.event.startSec + walkEnd) / 2;
          const leftPercent = ((centerSec - minStart) / totalRange) * 100;
          const clampedLeft = Math.max(0, Math.min(100, leftPercent));
          const translateX = -clampedLeft;
          const event = hoveredWalking.event;
          const info = getActionDisplayInfo(event.action);
          const durationSec = walkEnd - event.startSec;
          
          return (
            <div
              className="absolute bottom-full mb-1 pointer-events-none"
              style={{ 
                left: `${clampedLeft}%`,
                transform: `translateX(${translateX}%)`,
                zIndex: 9999,
              }}
            >
              <div className="bg-[var(--bg-secondary)] border border-[var(--border-color)] rounded-lg shadow-xl p-2 min-w-[140px]">
                <div className="flex items-center gap-1 mb-1 pb-1 border-b border-[var(--border-color)]">
                  <span className="text-sm">🚶</span>
                  <span className="text-xs font-medium text-[var(--text-secondary)]">Walking to</span>
                </div>
                <div className="flex items-center gap-1 text-xs mb-1">
                  <span>{info.icon}</span>
                  <span style={{ color: info.color }}>{info.label}</span>
                  {getActionIndex(event.action) !== null && (
                    <span 
                      className="text-[10px] px-1 rounded bg-[var(--bg-tertiary)] font-mono"
                      style={{ color: info.color }}
                    >
                      #{getActionIndex(event.action)}
                    </span>
                  )}
                  <span className="text-[10px] text-[var(--text-secondary)]">@{event.targetNode}</span>
                </div>
                <div className="text-[10px] text-[var(--text-secondary)] mb-2">
                  {durationSec.toFixed(0)}s {event.endSec === 0 ? '(in progress)' : ''}
                </div>
                {event.needsAt && <NeedsBars needs={event.needsAt} />}
              </div>
            </div>
          );
        })()}
        
        {/* Incident tooltip */}
        {hoveredIncident && (() => {
          const leftPercent = ((hoveredIncident.entry.startSec - minStart) / totalRange) * 100;
          const clampedLeft = Math.max(0, Math.min(100, leftPercent));
          const translateX = -clampedLeft;
          const entry = hoveredIncident.entry;
          const info = getActionDisplayInfo(entry.action);
          
          return (
            <div
              className="absolute bottom-full mb-1 pointer-events-none"
              style={{ 
                left: `${clampedLeft}%`,
                transform: `translateX(${translateX}%)`,
                zIndex: 9999,
              }}
            >
              <div className="bg-[var(--bg-secondary)] border border-[var(--border-color)] rounded-lg shadow-xl p-2 min-w-[140px]">
                <div className="flex items-center gap-1 mb-1 pb-1 border-b border-[var(--border-color)]">
                  <span className="text-sm">{info.icon}</span>
                  <span className="text-xs font-medium" style={{ color: info.color }}>{info.label}</span>
                </div>
                <div className="text-[10px] text-[var(--text-secondary)] mb-1">
                  Involuntary incident
                </div>
                <div className="flex items-center justify-between text-[10px] mb-2">
                  <span className="text-[var(--text-secondary)]">Score:</span>
                  <span className={`font-mono font-bold ${entry.scoreAfter >= 0 ? 'text-green-400' : 'text-red-400'}`}>
                    {entry.scoreAfter >= 0 ? '+' : ''}{entry.scoreAfter.toFixed(1)}
                  </span>
                </div>
                {entry.needsAfter && <NeedsBars needs={entry.needsAfter} />}
              </div>
            </div>
          );
        })()}
        
        {/* Tooltip */}
        {hoveredEntry && (() => {
          const leftPercent = ((hoveredEntry.entry.startSec + hoveredEntry.entry.durationSec / 2 - minStart) / totalRange) * 100;
          const clampedLeft = Math.max(0, Math.min(100, leftPercent));
          
          // Smooth interpolation: at 0% position → translateX(0%), at 100% → translateX(-100%)
          // This keeps the tooltip within bounds at all positions
          const translateX = -clampedLeft;
          
          return (
            <div
              className="absolute bottom-full mb-1 pointer-events-none"
              style={{ 
                left: `${clampedLeft}%`,
                transform: `translateX(${translateX}%)`,
                zIndex: 9999,
              }}
            >
              <NeedsTooltip entry={hoveredEntry.entry} />
            </div>
          );
        })()}
      </div>

      {/* Zone strip - shows stage/zone over time (continuous, zone changes at action END) */}
      <div className="relative h-1.5 bg-[var(--bg-tertiary)] rounded-sm overflow-hidden shrink-0">
        {regularTimeline.map((entry, i) => {
          // Zone DURING action uses PREVIOUS action's stageAfter (zone changes at action end)
          const prevStage = i > 0 ? regularTimeline[i - 1].stageAfter : 'to_entrance';
          const zoneInfo = getZoneInfo(prevStage);
          
          const entryEnd = entry.startSec + entry.durationSec;
          // This segment covers from action start to action end
          let segmentEnd = entryEnd;
          
          // Clip to current time if effectiveNowSec is defined (don't show future)
          if (effectiveNowSec !== undefined) {
            segmentEnd = Math.min(segmentEnd, effectiveNowSec);
          }
          
          // Skip segments that would start after effectiveNowSec
          if (effectiveNowSec !== undefined && entry.startSec > effectiveNowSec) {
            return null;
          }
          
          const left = ((entry.startSec - minStart) / totalRange) * 100;
          const width = Math.max(0.5, ((segmentEnd - entry.startSec) / totalRange) * 100);
          
          return (
            <div
              key={`zone-${i}`}
              className="absolute h-full"
              style={{
                left: `${left}%`,
                width: `${width}%`,
                backgroundColor: zoneInfo.color,
              }}
              title={zoneInfo.label}
            />
          );
        })}
        {/* Gap segments between actions - use previous action's stageAfter */}
        {regularTimeline.map((entry, i) => {
          if (i === regularTimeline.length - 1) return null; // No gap after last action
          
          const entryEnd = entry.startSec + entry.durationSec;
          const nextStart = regularTimeline[i + 1].startSec;
          if (nextStart <= entryEnd) return null; // No gap
          
          // Gap uses current action's stageAfter (zone after action completed)
          const zoneInfo = getZoneInfo(entry.stageAfter);
          
          let segmentEnd = nextStart;
          
          // Clip to current time if effectiveNowSec is defined
          if (effectiveNowSec !== undefined) {
            segmentEnd = Math.min(segmentEnd, effectiveNowSec);
          }
          
          // Skip if gap starts after effectiveNowSec
          if (effectiveNowSec !== undefined && entryEnd > effectiveNowSec) {
            return null;
          }
          
          const left = ((entryEnd - minStart) / totalRange) * 100;
          const width = Math.max(0.5, ((segmentEnd - entryEnd) / totalRange) * 100);
          
          return (
            <div
              key={`gap-${i}`}
              className="absolute h-full"
              style={{
                left: `${left}%`,
                width: `${width}%`,
                backgroundColor: zoneInfo.color,
              }}
              title={zoneInfo.label}
            />
          );
        })}
        {/* Trailing segment after last action until effectiveNowSec - skip if agent is done */}
        {regularTimeline.length > 0 && effectiveNowSec !== undefined && !isAgentDone && (() => {
          const lastEntry = regularTimeline[regularTimeline.length - 1];
          const lastEnd = lastEntry.startSec + lastEntry.durationSec;
          if (lastEnd >= effectiveNowSec) return null;
          
          const zoneInfo = getZoneInfo(lastEntry.stageAfter);
          const left = ((lastEnd - minStart) / totalRange) * 100;
          const width = ((effectiveNowSec - lastEnd) / totalRange) * 100;
          
          return (
            <div
              className="absolute h-full"
              style={{
                left: `${left}%`,
                width: `${width}%`,
                backgroundColor: zoneInfo.color,
              }}
              title={zoneInfo.label}
            />
          );
        })()}
        {/* Current time marker for zone strip */}
        {effectiveNowSec !== undefined && effectiveNowSec > minStart && effectiveNowSec <= maxEnd && (
          <div
            className="absolute h-full w-0.5 bg-white/70 pointer-events-none"
            style={{ left: `${((effectiveNowSec - minStart) / totalRange) * 100}%` }}
          />
        )}
      </div>

      {/* Score Chart - include incomplete events (queue abandons, incidents) */}
      <ScoreChart timeline={timeline} incompleteEvents={incompleteEvents} minTime={minStart} maxTime={maxEnd} />
    </div>
  );
}
