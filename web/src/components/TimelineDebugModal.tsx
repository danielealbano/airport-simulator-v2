import type { AgentDTO, TimelineEntryDTO, DebugEntryDTO, IncompleteEventDTO, NeedsDTO } from '../types';

interface TimelineDebugModalProps {
  agent: AgentDTO;
  debugLog: DebugEntryDTO[]; // Accumulated debug log from parent
  onClose: () => void;
}

// Unified log entry type for merging debug + timeline + incomplete events
interface UnifiedLogEntry {
  sec: number;
  msg: string;
  type: 'timeline' | 'incomplete' | 'debug';
}

function formatNeeds(n: NeedsDTO): string {
  return `h=${(n.hunger*100).toFixed(0)}% t=${(n.thirst*100).toFixed(0)}% pe=${(n.pee*100).toFixed(0)}% po=${(n.poo*100).toFixed(0)}% ti=${(n.tired*100).toFixed(0)}% so=${(n.social*100).toFixed(0)}% pa=${(n.panic*100).toFixed(0)}% sm=${(n.smoke*100).toFixed(0)}%`;
}

function timelineToLogEntry(e: TimelineEntryDTO): UnifiedLogEntry {
  const endSec = e.startSec + e.durationSec;
  const queuePart = e.queueWaitSec > 0 ? ` [q:${e.queueWaitSec.toFixed(0)}s svc:${(e.durationSec - e.queueWaitSec).toFixed(0)}s]` : '';
  const msg = `✓ ${e.action.toUpperCase()} ${e.durationSec.toFixed(0)}s @${e.targetNode}${queuePart} | score:${e.scoreAfter.toFixed(2)} | ${formatNeeds(e.needsAfter)}`;
  return { sec: endSec, msg, type: 'timeline' };
}

function incompleteToLogEntry(e: IncompleteEventDTO): UnifiedLogEntry {
  const icon = e.reason === 'abandoned' ? '🚫' : '⛔';
  const reasonText = e.reason === 'abandoned' 
    ? `ABANDONED after ${e.waitedSec.toFixed(0)}s` 
    : 'QUEUE FULL';
  const msg = `${icon} ${e.action.toUpperCase()} @${e.targetNode} ${reasonText}`;
  return { sec: e.atSec, msg, type: 'incomplete' };
}

function debugToLogEntry(e: DebugEntryDTO): UnifiedLogEntry {
  return { sec: e.sec, msg: e.msg, type: 'debug' };
}

function calcPadWidth(maxSec: number): number {
  if (maxSec <= 0) return 4;
  return Math.max(4, Math.floor(Math.log10(maxSec)) + 1);
}

function formatTimelineDebug(agent: AgentDTO, debugLog: DebugEntryDTO[]): string {
  const lines: string[] = [];
  lines.push(`=== AGENT ${agent.id} DEBUG ===`);
  lines.push(`Stage: ${agent.stage} | Score: ${agent.score.toFixed(2)} | Flight: ${agent.flightId} | Depart: ${agent.departAtSec}s`);
  lines.push(`Position: node=${agent.posNode} | zone=${agent.zone} | (${agent.posX.toFixed(1)}, ${agent.posY.toFixed(1)})`);
  lines.push(`Needs: hunger=${(agent.needs.hunger*100).toFixed(0)}% thirst=${(agent.needs.thirst*100).toFixed(0)}% pee=${(agent.needs.pee*100).toFixed(0)}% poo=${(agent.needs.poo*100).toFixed(0)}% tired=${(agent.needs.tired*100).toFixed(0)}% social=${(agent.needs.social*100).toFixed(0)}% panic=${(agent.needs.panic*100).toFixed(0)}% smoke=${(agent.needs.smoke*100).toFixed(0)}%`);
  lines.push('');
  
  // Merge timeline + incomplete events + accumulated debug log into unified entries
  const entries: UnifiedLogEntry[] = [];
  
  if (agent.timeline && agent.timeline.length > 0) {
    entries.push(...agent.timeline.map(timelineToLogEntry));
  }
  if (agent.incompleteEvents && agent.incompleteEvents.length > 0) {
    entries.push(...agent.incompleteEvents.map(incompleteToLogEntry));
  }
  if (debugLog.length > 0) {
    entries.push(...debugLog.map(debugToLogEntry));
  }
  
  // Sort by timestamp
  entries.sort((a, b) => a.sec - b.sec);
  
  // Calculate padding width based on max timestamp
  const maxSec = Math.max(agent.departAtSec, ...entries.map(e => e.sec));
  const padWidth = calcPadWidth(maxSec);
  
  lines.push(`Debug Log (${entries.length} entries):`);
  lines.push('─'.repeat(100));
  
  if (entries.length > 0) {
    entries.forEach((e) => {
      const secStr = Math.floor(e.sec).toString().padStart(padWidth, '0');
      lines.push(`[${secStr}s] ${e.msg}`);
    });
  } else {
    lines.push('(no entries)');
  }
  
  lines.push('─'.repeat(100));
  return lines.join('\n');
}

export function TimelineDebugModal({ agent, debugLog, onClose }: TimelineDebugModalProps) {
  const debugText = formatTimelineDebug(agent, debugLog);
  
  const handleCopy = () => {
    navigator.clipboard.writeText(debugText);
  };
  
  return (
    <div className="fixed inset-0 bg-black/60 flex items-center justify-center z-[60]" onClick={onClose}>
      <div 
        className="bg-[var(--bg-secondary)] border border-[var(--border-color)] rounded-lg shadow-xl max-w-3xl max-h-[80vh] overflow-hidden flex flex-col"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between p-3 border-b border-[var(--border-color)]">
          <h3 className="text-sm font-semibold">Timeline Debug - Agent {agent.id}</h3>
          <div className="flex items-center gap-2">
            <button
              onClick={handleCopy}
              className="px-2 py-1 text-xs bg-blue-600 hover:bg-blue-700 rounded text-white"
            >
              Copy
            </button>
            <button
              onClick={onClose}
              className="px-2 py-1 text-xs bg-[var(--bg-tertiary)] hover:bg-[var(--bg-primary)] rounded"
            >
              Close
            </button>
          </div>
        </div>
        <pre className="p-3 text-[11px] font-mono overflow-auto whitespace-pre text-[var(--text-secondary)]">
          {debugText}
        </pre>
      </div>
    </div>
  );
}

