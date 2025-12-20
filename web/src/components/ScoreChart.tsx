import { useState } from 'react';
import type { TimelineEntryDTO, IncompleteEventDTO } from '../types';

interface ScorePoint {
  time: number;
  score: number;
  isIncomplete: boolean;
  action?: string;
  reason?: string;
}

interface ScoreChartProps {
  timeline: TimelineEntryDTO[];
  incompleteEvents?: IncompleteEventDTO[];
  minTime: number;
  maxTime: number;
}

export function ScoreChart({ timeline, incompleteEvents, minTime, maxTime }: ScoreChartProps) {
  const [hoveredPoint, setHoveredPoint] = useState<{ index: number; point: ScorePoint; xPercent: number; yPercent: number } | null>(null);

  if ((!timeline || timeline.length === 0) && (!incompleteEvents || incompleteEvents.length === 0)) return null;

  const padding = { top: 8, bottom: 4 };

  // Build data points from timeline (scoreAfter at end of each action)
  const timelinePoints: ScorePoint[] = (timeline || []).map((entry) => ({
    time: entry.startSec + entry.durationSec,
    score: entry.scoreAfter,
    isIncomplete: false,
    action: entry.action,
  }));

  // Build data points from incomplete events (abandoned queues, incidents)
  const incompletePoints: ScorePoint[] = (incompleteEvents || []).map((event) => ({
    time: event.atSec,
    score: event.scoreAfter,
    isIncomplete: true,
    action: event.action,
    reason: event.reason,
  }));

  // Merge and sort all points by time
  const points = [...timelinePoints, ...incompletePoints].sort((a, b) => a.time - b.time);

  if (points.length === 0) return null;

  // Calculate score bounds (symmetric around zero)
  const scores = points.map((p) => p.score);
  const rawMax = Math.max(...scores);
  const rawMin = Math.min(...scores);
  const absMax = Math.max(Math.abs(rawMax), Math.abs(rawMin), 1);
  const scaleMax = absMax;
  const scaleMin = -absMax;
  const scaleRange = scaleMax - scaleMin;

  const timeRange = maxTime - minTime || 1;

  // Virtual height for SVG viewBox
  const virtualHeight = 100;
  const chartHeight = virtualHeight - padding.top - padding.bottom;

  // Convert to SVG coordinates
  const toX = (time: number) => ((time - minTime) / timeRange) * 100;
  const toY = (score: number) => {
    const normalized = (scaleMax - score) / scaleRange; // 0 at top, 1 at bottom
    return padding.top + normalized * chartHeight;
  };

  // Build path with straight lines between points
  const buildPath = (pts: { time: number; score: number }[]): string => {
    if (pts.length < 2) return '';
    
    const coords = pts.map(p => ({ x: toX(p.time), y: toY(p.score) }));
    
    let path = `M${coords[0].x},${coords[0].y}`;
    
    for (let i = 1; i < coords.length; i++) {
      path += ` L${coords[i].x},${coords[i].y}`;
    }
    
    return path;
  };

  // Build segments with color changes at zero crossings
  const buildColoredSegments = (pts: { time: number; score: number }[]) => {
    const segments: { points: { time: number; score: number }[]; color: string }[] = [];
    if (pts.length === 0) return segments;
    
    let currentSegment: { time: number; score: number }[] = [pts[0]];
    let currentColor = pts[0].score >= 0 ? '#22c55e' : '#ef4444';

    for (let i = 1; i < pts.length; i++) {
      const prev = pts[i - 1];
      const curr = pts[i];
      
      // Check if crosses zero
      if ((prev.score >= 0 && curr.score < 0) || (prev.score < 0 && curr.score >= 0)) {
        // Find zero crossing point
        const t = prev.score / (prev.score - curr.score);
        const crossTime = prev.time + t * (curr.time - prev.time);
        const crossPoint = { time: crossTime, score: 0 };
        
        // Close current segment at crossing
        currentSegment.push(crossPoint);
        segments.push({ points: [...currentSegment], color: currentColor });
        
        // Start new segment from crossing
        currentColor = curr.score >= 0 ? '#22c55e' : '#ef4444';
        currentSegment = [crossPoint, curr];
      } else {
        currentSegment.push(curr);
      }
    }
    
    // Push final segment
    if (currentSegment.length > 1) {
      segments.push({ points: currentSegment, color: currentColor });
    }
    
    return segments;
  };

  const segments = buildColoredSegments(points);
  const zeroY = toY(0);

  // Count incomplete events for header
  const incompleteCount = incompletePoints.length;

  return (
    <div className="flex flex-col">
      {/* Label */}
      <div className="flex items-center justify-between mb-0.5">
        <div className="flex items-center gap-2">
          <h4 className="text-[10px] font-semibold text-[var(--text-secondary)] uppercase">Score</h4>
          {incompleteCount > 0 && (
            <span className="text-[8px] font-mono text-amber-400">
              ({incompleteCount} abandon{incompleteCount > 1 ? 's' : ''})
            </span>
          )}
        </div>
        <div className="flex items-center gap-3 text-[8px] font-mono text-[var(--text-secondary)]">
          <span>Min: <span className={rawMin < 0 ? 'text-red-400' : 'text-green-400'}>{rawMin.toFixed(1)}</span></span>
          <span>Max: <span className={rawMax >= 0 ? 'text-green-400' : 'text-red-400'}>{rawMax >= 0 ? '+' : ''}{rawMax.toFixed(1)}</span></span>
        </div>
      </div>
      
      {/* Chart container - fixed height */}
      <div className="relative h-32">
        <svg
          viewBox={`0 0 100 ${virtualHeight}`}
          preserveAspectRatio="none"
          className="w-full h-full"
        >
          {/* Zero line - only if zero is within visible range */}
          {scaleMin <= 0 && scaleMax >= 0 && (
            <line
              x1="0"
              y1={zeroY}
              x2="100"
              y2={zeroY}
              stroke="var(--text-secondary)"
              strokeWidth="0.5"
              strokeDasharray="2,2"
              opacity="0.4"
              vectorEffect="non-scaling-stroke"
            />
          )}
          
          {/* Line segments */}
          {segments.map((seg, i) => (
            <path
              key={i}
              d={buildPath(seg.points)}
              fill="none"
              stroke={seg.color}
              strokeWidth="2"
              vectorEffect="non-scaling-stroke"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          ))}
          
        </svg>
        
        {/* Circle markers at each point */}
        {points.map((p, i) => {
          const xPercent = toX(p.time);
          const yPercent = toY(p.score);
          
          if (p.isIncomplete) {
            // Incomplete events: amber diamond marker
            return (
              <div
                key={`marker-${i}`}
                className="absolute w-2.5 h-2.5 bg-amber-500 border border-amber-300"
                style={{
                  left: `${xPercent}%`,
                  top: `${yPercent}%`,
                  transform: 'translate(-50%, -50%) rotate(45deg)',
                }}
              />
            );
          }
          
          // Normal timeline: circle marker
          const color = p.score >= 0 ? '#4ade80' : '#f87171';
          return (
            <div
              key={`marker-${i}`}
              className="absolute w-2 h-2 rounded-full"
              style={{
                left: `${xPercent}%`,
                top: `${yPercent}%`,
                transform: 'translate(-50%, -50%)',
                backgroundColor: color,
              }}
            />
          );
        })}
        
        {/* Invisible hover areas for each point */}
        {points.map((p, i) => {
          const xPercent = toX(p.time);
          const yPercent = toY(p.score);
          
          return (
            <div
              key={`hover-${i}`}
              className="absolute w-4 h-4 cursor-pointer"
              style={{
                left: `${xPercent}%`,
                top: `${yPercent}%`,
                transform: 'translate(-50%, -50%)',
              }}
              onMouseEnter={() => setHoveredPoint({ index: i, point: p, xPercent, yPercent })}
              onMouseLeave={() => setHoveredPoint(null)}
            />
          );
        })}
        
        {/* Hover tooltip */}
        {hoveredPoint && (
          <div
            className={`absolute px-1.5 py-0.5 rounded text-[9px] font-mono font-medium pointer-events-none whitespace-nowrap z-10 ${
              hoveredPoint.point.isIncomplete
                ? 'bg-amber-500/90 text-white'
                : hoveredPoint.point.score >= 0 
                  ? 'bg-green-500/90 text-white' 
                  : 'bg-red-500/90 text-white'
            }`}
            style={{
              left: `${Math.max(0, Math.min(100, hoveredPoint.xPercent))}%`,
              top: `${Math.max(0, Math.min(100, hoveredPoint.yPercent))}%`,
              transform: 'translate(-50%, -150%)',
            }}
          >
            {hoveredPoint.point.isIncomplete && (
              <span className="mr-1">⚠</span>
            )}
            {hoveredPoint.point.score >= 0 ? '+' : ''}{hoveredPoint.point.score.toFixed(1)}
            {hoveredPoint.point.isIncomplete && hoveredPoint.point.reason && (
              <span className="ml-1 opacity-75">({hoveredPoint.point.reason})</span>
            )}
          </div>
        )}
        
        {/* Scale labels on left side */}
        <div className="absolute left-0 top-0 text-[8px] font-mono text-[var(--text-secondary)]/70">
          {scaleMax >= 0 ? '+' : ''}{scaleMax.toFixed(0)}
        </div>
        <div className="absolute left-0 bottom-0 text-[8px] font-mono text-[var(--text-secondary)]/70">
          {scaleMin >= 0 ? '+' : ''}{scaleMin.toFixed(0)}
        </div>
        {/* Zero label - only if zero is within visible range */}
        {scaleMin < 0 && scaleMax > 0 && (
          <div 
            className="absolute left-0 text-[8px] font-mono text-[var(--text-secondary)]/50"
            style={{ top: `${toY(0)}%`, transform: 'translateY(-50%)' }}
          >
            0
          </div>
        )}
      </div>
    </div>
  );
}
