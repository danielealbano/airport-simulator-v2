import type { AgentDTO } from '../types';

interface TimelineDebugModalProps {
  agent: AgentDTO;
  onClose: () => void;
}

function formatTimelineDebug(agent: AgentDTO): string {
  const lines: string[] = [];
  lines.push(`=== AGENT ${agent.id} TIMELINE DEBUG ===`);
  lines.push(`Stage: ${agent.stage} | Score: ${agent.score.toFixed(2)} | Flight: ${agent.flightId} | Depart: ${agent.departAtSec}s`);
  lines.push(`Needs: hunger=${(agent.needs.hunger*100).toFixed(0)}% thirst=${(agent.needs.thirst*100).toFixed(0)}% pee=${(agent.needs.pee*100).toFixed(0)}% poo=${(agent.needs.poo*100).toFixed(0)}% tired=${(agent.needs.tired*100).toFixed(0)}% social=${(agent.needs.social*100).toFixed(0)}% panic=${(agent.needs.panic*100).toFixed(0)}% smoke=${(agent.needs.smoke*100).toFixed(0)}%`);
  lines.push('');
  lines.push(`Timeline (${agent.timeline?.length || 0} entries):`);
  lines.push('─'.repeat(80));
  
  if (agent.timeline && agent.timeline.length > 0) {
    agent.timeline.forEach((e, i) => {
      const endSec = e.startSec + e.durationSec;
      const queuePart = e.queueWaitSec > 0 ? ` [queue:${e.queueWaitSec.toFixed(1)}s service:${(e.durationSec - e.queueWaitSec).toFixed(1)}s]` : '';
      // For stage progression actions, show the resulting stage to indicate what checkpoint was passed
      const isStageAction = ['enter_airport', 'checkin', 'security_entry', 'board'].includes(e.action);
      const stagePart = isStageAction ? ` → ${e.stageAfter}` : '';
      lines.push(`${String(i+1).padStart(3)}. ${e.startSec.toFixed(1)}s-${endSec.toFixed(1)}s (${e.durationSec.toFixed(1)}s) ${e.action.toUpperCase()}${stagePart} node:${e.targetNode}${queuePart} score:${e.scoreAfter.toFixed(2)}`);
      const n = e.needsAfter;
      lines.push(`     → needs: h=${(n.hunger*100).toFixed(0)}% t=${(n.thirst*100).toFixed(0)}% pe=${(n.pee*100).toFixed(0)}% po=${(n.poo*100).toFixed(0)}% ti=${(n.tired*100).toFixed(0)}% so=${(n.social*100).toFixed(0)}% pa=${(n.panic*100).toFixed(0)}% sm=${(n.smoke*100).toFixed(0)}%`);
    });
  } else {
    lines.push('(no entries)');
  }
  
  lines.push('─'.repeat(80));
  return lines.join('\n');
}

export function TimelineDebugModal({ agent, onClose }: TimelineDebugModalProps) {
  const debugText = formatTimelineDebug(agent);
  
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

