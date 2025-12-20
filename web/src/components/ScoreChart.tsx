import { useState } from 'react';
import type { TimelineEntryDTO } from '../types';

interface ScoreChartProps {
  timeline: TimelineEntryDTO[];
  minTime: number;
  maxTime: number;
}

export function ScoreChart({ timeline, minTime, maxTime }: ScoreChartProps) {
  const [hoveredPoint, setHoveredPoint] = useState<{ index: number; score: number; xPercent: number; yPercent: number } | null>(null);

  if (!timeline || timeline.length === 0) return null;

  const padding = { top: 8, bottom: 4 };

  // Build data points: start at 0, then scoreAfter at end of each action
  const points: { time: number; score: number }[] = [
    { time: timeline[0].startSec, score: 0 },
  ];
  for (const entry of timeline) {
    points.push({
      time: entry.startSec + entry.durationSec,
      score: entry.scoreAfter,
    });
  }

  // Calculate score bounds with 10% padding
  const scores = points.map((p) => p.score);
  const rawMax = Math.max(...scores);
  const rawMin = Math.min(...scores);
  const range = rawMax - rawMin || 1;
  const paddingAmount = range * 0.1;
  const scaleMax = rawMax + paddingAmount;
  const scaleMin = rawMin - paddingAmount;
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

  // Build smooth curved path using quadratic bezier curves
  const buildCurvedPath = (pts: { time: number; score: number }[]): string => {
    if (pts.length < 2) return '';
    
    const coords = pts.map(p => ({ x: toX(p.time), y: toY(p.score) }));
    
    let path = `M${coords[0].x},${coords[0].y}`;
    
    for (let i = 0; i < coords.length - 1; i++) {
      const p0 = coords[i];
      const p1 = coords[i + 1];
      
      // Control point at midpoint horizontally
      const cpX = (p0.x + p1.x) / 2;
      
      // Use quadratic bezier for smooth curves
      path += ` Q${cpX},${p0.y} ${cpX},${(p0.y + p1.y) / 2}`;
      path += ` Q${cpX},${p1.y} ${p1.x},${p1.y}`;
    }
    
    return path;
  };

  // Build segments with color changes at zero crossings
  const buildColoredSegments = (pts: { time: number; score: number }[]) => {
    const segments: { points: { time: number; score: number }[]; color: string }[] = [];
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

  return (
    <div className="flex-1 min-h-0 flex flex-col">
      {/* Label */}
      <div className="flex items-center justify-between mb-0.5 shrink-0">
        <h4 className="text-[10px] font-semibold text-[var(--text-secondary)] uppercase">Score</h4>
        <div className="flex items-center gap-3 text-[8px] font-mono text-[var(--text-secondary)]">
          <span>Min: <span className={rawMin < 0 ? 'text-red-400' : 'text-green-400'}>{rawMin.toFixed(1)}</span></span>
          <span>Max: <span className={rawMax >= 0 ? 'text-green-400' : 'text-red-400'}>{rawMax >= 0 ? '+' : ''}{rawMax.toFixed(1)}</span></span>
        </div>
      </div>
      
      {/* Chart container */}
      <div className="flex-1 relative min-h-[40px]">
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
          
          {/* Curved line segments */}
          {segments.map((seg, i) => (
            <path
              key={i}
              d={buildCurvedPath(seg.points)}
              fill="none"
              stroke={seg.color}
              strokeWidth="2"
              vectorEffect="non-scaling-stroke"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          ))}
          
          {/* Vertical line markers at each action point */}
          {points.map((p, i) => {
            if (i === 0) return null; // Skip first point (starting point)
            const x = toX(p.time);
            const y = toY(p.score);
            const color = p.score >= 0 ? '#22c55e' : '#ef4444';
            
            // Small vertical line
            const lineHeight = 6;
            
            return (
              <line
                key={i}
                x1={x}
                y1={y - lineHeight / 2}
                x2={x}
                y2={y + lineHeight / 2}
                stroke={color}
                strokeWidth="2"
                vectorEffect="non-scaling-stroke"
                strokeLinecap="round"
              />
            );
          })}
        </svg>
        
        {/* Invisible hover areas for each point */}
        {points.map((p, i) => {
          if (i === 0) return null; // Skip first point
          const xPercent = toX(p.time);
          const yPercent = ((scaleMax - p.score) / scaleRange) * 100;
          
          return (
            <div
              key={`hover-${i}`}
              className="absolute w-4 h-4 cursor-pointer"
              style={{
                left: `${xPercent}%`,
                top: `${yPercent}%`,
                transform: 'translate(-50%, -50%)',
              }}
              onMouseEnter={() => setHoveredPoint({ index: i, score: p.score, xPercent, yPercent })}
              onMouseLeave={() => setHoveredPoint(null)}
            />
          );
        })}
        
        {/* Hover tooltip */}
        {hoveredPoint && (
          <div
            className={`absolute px-1.5 py-0.5 rounded text-[9px] font-mono font-medium pointer-events-none whitespace-nowrap z-10 ${
              hoveredPoint.score >= 0 
                ? 'bg-green-500/90 text-white' 
                : 'bg-red-500/90 text-white'
            }`}
            style={{
              left: `${hoveredPoint.xPercent}%`,
              top: `${hoveredPoint.yPercent}%`,
              transform: 'translate(-50%, -150%)',
            }}
          >
            {hoveredPoint.score >= 0 ? '+' : ''}{hoveredPoint.score.toFixed(1)}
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
            style={{ top: `${((scaleMax - 0) / scaleRange) * 100}%`, transform: 'translateY(-50%)' }}
          >
            0
          </div>
        )}
      </div>
    </div>
  );
}
