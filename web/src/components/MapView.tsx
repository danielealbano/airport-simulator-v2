import { useMemo, useCallback, useState, useRef, useEffect } from 'react';
import type { AirportDTO, AgentDTO, NodeDTO } from '../types';

interface MapViewProps {
  airport: AirportDTO | null;
  agents: AgentDTO[];
  selectedAgentId: number | null;
  onSelectAgent: (id: number | null) => void;
  showWaypoints?: boolean;
  speed?: number; // Speed multiplier for transition calculation
  highlightedNodeId?: number | null; // Node to highlight (e.g. from timeline hover)
  episode?: number; // Episode number - used to force re-render of agent elements on new episode
}

const MIN_ZOOM = 0.5;
const MAX_ZOOM = 10;
const ZOOM_STEP = 0.15;
const PAN_STEP = 30;

const NODE_COLORS: Record<string, string> = {
  waypoint: '#9ca3af',
  checkin: '#a3e635',        // Lime-400 - matches check-in progress
  security_entry: '#f59e0b', // Amber-500 - security warning
  security_exit: '#f59e0b',
  gate: '#6366f1',           // Indigo-500 - destination
  food: '#ea580c',           // Orange-600 - warm food
  drink: '#0891b2',          // Cyan-600 - water
  wc: '#c026d3',             // Fuchsia-600 - bathroom
  urinal: '#c026d3',
  bench: '#7c3aed',          // Violet-600 - resting
  social_spot: '#db2777',    // Pink-600 - social
  calm_spot: '#0f766e',      // Teal-700 - calming
  smoking_area: '#a16207',   // Yellow-700 - tobacco
  bus_drop: '#3b82f6',
  car_drop: '#22c55e',       // Green-500 - entry
  taxi_drop: '#eab308',
  entrance: '#22c55e',       // Green-500 - entry
};

const NODE_ICONS: Record<string, string> = {
  checkin: '🎫',
  security_entry: '🚪',
  security_exit: '✓',
  gate: '🛫',
  food: '🍔',
  drink: '🥤',
  wc: '🚻',
  urinal: '🚹',
  bench: '💺',
  social_spot: '💬',
  calm_spot: '🧘',
  smoking_area: '🚬',
  bus_drop: '🚌',
  car_drop: '🚗',
  taxi_drop: '🚕',
  entrance: '🚪',
};

// Node radii in map units - must match pkg/airport/generate.go constants
const NODE_VISUAL_RADIUS = 0.4;
const WAYPOINT_VISUAL_RADIUS = 0.15;

// Zone colors by zone ID: -1=outside, 0=landside, 1=airside
const ZONE_COLORS: Record<number, { fill: string; stroke: string }> = {
  [-1]: { fill: 'rgba(156, 163, 175, 0.2)', stroke: 'rgba(156, 163, 175, 0.6)' }, // outside - gray
  [0]: { fill: 'rgba(59, 130, 246, 0.2)', stroke: 'rgba(59, 130, 246, 0.6)' },   // landside - blue
  [1]: { fill: 'rgba(34, 197, 94, 0.2)', stroke: 'rgba(34, 197, 94, 0.6)' },     // airside - green
};

// Temperature to color: only show warm areas near radiators (pure red tones)
function temperatureToColor(temp: number, _baseTemp: number = 15, targetTemp: number = 21): string {
  const deviation = temp - targetTemp;
  
  // Only show warm areas (near radiators)
  if (deviation <= 0) {
    // At or below target: no overlay
    return 'transparent';
  } else if (deviation <= 2) {
    // Slightly warm: very light red
    return 'rgba(255, 50, 50, 0.06)';
  } else if (deviation <= 4) {
    // Warm: light red
    return 'rgba(255, 30, 30, 0.12)';
  } else if (deviation <= 6) {
    // Hot: medium red
    return 'rgba(255, 0, 0, 0.18)';
  } else {
    // Very hot: strong red
    return 'rgba(255, 0, 0, 0.25)';
  }
}

type FlowDirection = 'left-to-right' | 'right-to-left' | 'top-to-bottom' | 'bottom-to-top';

function getMapFlowDirection(airport: AirportDTO): FlowDirection {
  // Find outside (zone -1) and airside (zone 1) to determine flow
  const outside = airport.zones.find(z => z.id === -1);
  const airside = airport.zones.find(z => z.id === 1);
  
  if (!outside || !airside) return 'left-to-right';
  
  const outsideCenterX = (outside.minX + outside.maxX) / 2;
  const outsideCenterY = (outside.minY + outside.maxY) / 2;
  const airsideCenterX = (airside.minX + airside.maxX) / 2;
  const airsideCenterY = (airside.minY + airside.maxY) / 2;
  
  const dx = airsideCenterX - outsideCenterX;
  const dy = airsideCenterY - outsideCenterY;
  
  // Determine primary axis of movement
  if (Math.abs(dx) > Math.abs(dy)) {
    return dx > 0 ? 'left-to-right' : 'right-to-left';
  } else {
    return dy > 0 ? 'top-to-bottom' : 'bottom-to-top';
  }
}

// Direction labels for the indicator
const DIRECTION_LABELS: Record<FlowDirection, string> = {
  'left-to-right': 'L → R',
  'right-to-left': 'R → L',
  'top-to-bottom': 'T → B',
  'bottom-to-top': 'B → T',
};

// Direction indicator showing the real/original map orientation
function MapDirectionIndicator({ direction }: { direction: FlowDirection }) {
  return (
    <div className="absolute top-2 left-2 z-10 bg-[var(--bg-secondary)]/90 backdrop-blur-sm border border-[var(--border-color)] rounded-lg shadow-lg px-2.5 py-1.5">
      <div className="text-[8px] text-center text-[var(--text-secondary)] uppercase tracking-wider mb-0.5">
        Direction
      </div>
      <div className="flex items-center justify-center gap-1.5 text-[11px] font-medium text-[var(--text-primary)]">
        <span>🚪</span>
        <span>{DIRECTION_LABELS[direction]}</span>
        <span>🛫</span>
      </div>
    </div>
  );
}

// Coordinate transformer to normalize map to always display left-to-right
interface CoordTransformer {
  transformPoint: (x: number, y: number) => { x: number; y: number };
  transformBounds: (minX: number, minY: number, maxX: number, maxY: number) => { minX: number; minY: number; maxX: number; maxY: number };
}

function createCoordTransformer(direction: FlowDirection, maxX: number, maxY: number): CoordTransformer {
  switch (direction) {
    case 'left-to-right':
      return {
        transformPoint: (x, y) => ({ x, y }),
        transformBounds: (minX, minY, maxX, maxY) => ({ minX, minY, maxX, maxY }),
      };
    case 'right-to-left':
      return {
        transformPoint: (x, y) => ({ x: maxX - x, y }),
        transformBounds: (bMinX, minY, bMaxX, maxY) => ({ minX: maxX - bMaxX, minY, maxX: maxX - bMinX, maxY }),
      };
    case 'top-to-bottom':
      // Rotate -90: entry (top) -> left, gates (bottom) -> right
      return {
        transformPoint: (x, y) => ({ x: y, y: maxX - x }),
        transformBounds: (bMinX, bMinY, bMaxX, bMaxY) => ({ minX: bMinY, minY: maxX - bMaxX, maxX: bMaxY, maxY: maxX - bMinX }),
      };
    case 'bottom-to-top':
      // Rotate +90: entry (bottom) -> left, gates (top) -> right
      return {
        transformPoint: (x, y) => ({ x: maxY - y, y: x }),
        transformBounds: (bMinX, bMinY, bMaxX, bMaxY) => ({ minX: maxY - bMaxY, minY: bMinX, maxX: maxY - bMinY, maxY: bMaxX }),
      };
  }
}

export function MapView({ airport, agents, selectedAgentId, onSelectAgent, showWaypoints = false, speed = 1, highlightedNodeId, episode = 0 }: MapViewProps) {
  const [zoom, setZoom] = useState(1);
  const [pan, setPan] = useState({ x: 0, y: 0 });
  const [isDragging, setIsDragging] = useState(false);
  const [dragStart, setDragStart] = useState({ x: 0, y: 0 });
  const containerRef = useRef<HTMLDivElement>(null);

  // Calculate transition duration based on speed: no transition for speed >= 1
  const agentTransition = useMemo(() => {
    if (speed >= 1) return 'none';
    const durationMs = Math.round(50 / speed);
    return `cx ${durationMs}ms linear, cy ${durationMs}ms linear`;
  }, [speed]);

  // Calculate direction, transformer, and transformed data
  const { bounds, width, height, transformer, transformedNodes, transformedZones, direction } = useMemo(() => {
    if (!airport || airport.zones.length === 0) {
      const identity: CoordTransformer = {
        transformPoint: (x, y) => ({ x, y }),
        transformBounds: (minX, minY, maxX, maxY) => ({ minX, minY, maxX, maxY }),
      };
      return { bounds: { minX: 0, minY: 0 }, scale: 1, width: 600, height: 200, transformer: identity, transformedNodes: [], transformedZones: [], direction: 'left-to-right' as FlowDirection };
    }

    // First, calculate original bounds
    let origMinX = Infinity, origMinY = Infinity, origMaxX = -Infinity, origMaxY = -Infinity;
    for (const node of airport.nodes) {
      if (node.x < origMinX) origMinX = node.x;
      if (node.x > origMaxX) origMaxX = node.x;
      if (node.y < origMinY) origMinY = node.y;
      if (node.y > origMaxY) origMaxY = node.y;
    }
    
    if (!isFinite(origMinX)) {
      origMinX = Math.min(...airport.zones.map(z => z.minX));
      origMinY = Math.min(...airport.zones.map(z => z.minY));
      origMaxX = Math.max(...airport.zones.map(z => z.maxX));
      origMaxY = Math.max(...airport.zones.map(z => z.maxY));
    }

    // Get direction and create transformer
    const direction = getMapFlowDirection(airport);
    const trans = createCoordTransformer(direction, origMaxX, origMaxY);

    // Transform all nodes
    const tNodes = airport.nodes.map(node => {
      const { x, y } = trans.transformPoint(node.x, node.y);
      return { ...node, x, y };
    });

    // Transform all zones
    const tZones = airport.zones.map(zone => {
      const tb = trans.transformBounds(zone.minX, zone.minY, zone.maxX, zone.maxY);
      return { ...zone, minX: tb.minX, minY: tb.minY, maxX: tb.maxX, maxY: tb.maxY };
    });

    // Calculate new bounds from transformed nodes
    let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
    for (const node of tNodes) {
      if (node.x < minX) minX = node.x;
      if (node.x > maxX) maxX = node.x;
      if (node.y < minY) minY = node.y;
      if (node.y > maxY) maxY = node.y;
    }
    
    const padding = 15;
    const w = maxX - minX + padding * 2;
    const h = maxY - minY + padding * 2;
    
    return {
      bounds: { minX: minX - padding, minY: minY - padding },
      scale: Math.max(w, h) / 500,
      width: w,
      height: h,
      transformer: trans,
      transformedNodes: tNodes,
      transformedZones: tZones,
      direction,
    };
  }, [airport]);

  // Compute viewBox with zoom and pan
  const viewBox = useMemo(() => {
    const zoomedW = width / zoom;
    const zoomedH = height / zoom;
    const centerX = bounds.minX + width / 2;
    const centerY = bounds.minY + height / 2;
    const viewX = centerX - zoomedW / 2 + pan.x;
    const viewY = centerY - zoomedH / 2 + pan.y;
    return `${viewX} ${viewY} ${zoomedW} ${zoomedH}`;
  }, [bounds, width, height, zoom, pan]);

  // Zoom handlers
  const handleZoomIn = useCallback(() => {
    setZoom(z => Math.min(z * (1 + ZOOM_STEP), MAX_ZOOM));
  }, []);

  const handleZoomOut = useCallback(() => {
    setZoom(z => Math.max(z * (1 - ZOOM_STEP), MIN_ZOOM));
  }, []);

  const handleResetView = useCallback(() => {
    setZoom(1);
    setPan({ x: 0, y: 0 });
  }, []);

  // Wheel zoom
  const handleWheel = useCallback((e: React.WheelEvent) => {
    e.preventDefault();
    const delta = e.deltaY > 0 ? (1 - ZOOM_STEP) : (1 + ZOOM_STEP);
    setZoom(z => Math.max(MIN_ZOOM, Math.min(MAX_ZOOM, z * delta)));
  }, []);

  // Mouse drag for panning
  const handleMouseDown = useCallback((e: React.MouseEvent) => {
    if (e.button !== 0) return;
    setIsDragging(true);
    setDragStart({ x: e.clientX, y: e.clientY });
  }, []);

  const handleMouseMove = useCallback((e: React.MouseEvent) => {
    if (!isDragging) return;
    const container = containerRef.current;
    if (!container) return;
    
    const rect = container.getBoundingClientRect();
    const scaleX = (width / zoom) / rect.width;
    const scaleY = (height / zoom) / rect.height;
    
    const dx = (dragStart.x - e.clientX) * scaleX;
    const dy = (dragStart.y - e.clientY) * scaleY;
    
    setPan(p => ({ x: p.x + dx, y: p.y + dy }));
    setDragStart({ x: e.clientX, y: e.clientY });
  }, [isDragging, dragStart, width, height, zoom]);

  const handleMouseUp = useCallback(() => {
    setIsDragging(false);
  }, []);

  // Keyboard controls
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      // Ignore if focus is in an input
      if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return;
      
      const panAmount = PAN_STEP / zoom;
      
      switch (e.key) {
        case '+':
        case '=':
          e.preventDefault();
          handleZoomIn();
          break;
        case '-':
        case '_':
          e.preventDefault();
          handleZoomOut();
          break;
        case 'ArrowUp':
          e.preventDefault();
          setPan(p => ({ ...p, y: p.y - panAmount }));
          break;
        case 'ArrowDown':
          e.preventDefault();
          setPan(p => ({ ...p, y: p.y + panAmount }));
          break;
        case 'ArrowLeft':
          e.preventDefault();
          setPan(p => ({ ...p, x: p.x - panAmount }));
          break;
        case 'ArrowRight':
          e.preventDefault();
          setPan(p => ({ ...p, x: p.x + panAmount }));
          break;
        case '0':
          if (e.ctrlKey || e.metaKey) {
            e.preventDefault();
            handleResetView();
          }
          break;
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [zoom, handleZoomIn, handleZoomOut, handleResetView]);

  const getAgentColor = useCallback((agent: AgentDTO) => {
    if (agent.boarded) return '#22c55e';
    if (agent.missed) return '#ef4444';
    if (agent.done) return '#6b7280';
    switch (agent.stage) {
      case 'to_entrance': return '#9ca3af';
      case 'to_checkin': return '#8b5cf6';
      case 'to_security': return '#f97316';
      case 'to_gate': return '#06b6d4';
      default: return '#3b82f6';
    }
  }, []);

  const getNodeRadius = useCallback((node: NodeDTO) => {
    // Use fixed radii in map units to match generation spacing constraints
    if (node.type === 'waypoint') return WAYPOINT_VISUAL_RADIUS;
    return NODE_VISUAL_RADIUS;
  }, []);

  if (!airport) {
    return (
      <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
        <div className="text-center">
          <div className="text-3xl mb-2">🛫</div>
          <p className="text-sm">Waiting for airport data...</p>
        </div>
      </div>
    );
  }

  return (
    <div 
      ref={containerRef}
      className="w-full h-full flex items-center justify-center overflow-hidden relative select-none"
      onWheel={handleWheel}
      onMouseDown={handleMouseDown}
      onMouseMove={handleMouseMove}
      onMouseUp={handleMouseUp}
      onMouseLeave={handleMouseUp}
      style={{ cursor: isDragging ? 'grabbing' : 'grab' }}
    >
      {/* Real map orientation indicator */}
      <MapDirectionIndicator direction={direction} />

      {/* Zoom controls */}
      <div className="absolute top-2 right-2 z-10 flex flex-col gap-1">
        <button
          onClick={handleZoomIn}
          className="w-8 h-8 bg-[var(--bg-secondary)] hover:bg-[var(--bg-tertiary)] border border-[var(--border-color)] rounded text-[var(--text-primary)] font-bold text-lg flex items-center justify-center transition-colors"
          title="Zoom in (+)"
        >
          +
        </button>
        <button
          onClick={handleZoomOut}
          className="w-8 h-8 bg-[var(--bg-secondary)] hover:bg-[var(--bg-tertiary)] border border-[var(--border-color)] rounded text-[var(--text-primary)] font-bold text-lg flex items-center justify-center transition-colors"
          title="Zoom out (-)"
        >
          −
        </button>
        <button
          onClick={handleResetView}
          className="w-8 h-8 bg-[var(--bg-secondary)] hover:bg-[var(--bg-tertiary)] border border-[var(--border-color)] rounded text-[var(--text-primary)] text-xs flex items-center justify-center transition-colors"
          title="Reset view (Ctrl+0)"
        >
          ⌂
        </button>
      </div>

      {/* Zoom level indicator */}
      <div className="absolute bottom-2 right-2 z-10 text-xs text-[var(--text-secondary)] bg-[var(--bg-secondary)]/80 px-2 py-1 rounded border border-[var(--border-color)]">
        {Math.round(zoom * 100)}%
      </div>

      <svg
        key={`map-${episode}`}
        viewBox={viewBox}
        preserveAspectRatio="xMidYMid meet"
        className="w-full h-full"
      >
      {/* Thermal overlay - render first (background layer) */}
      {airport.thermalData && (
        <g className="thermal-overlay" opacity={0.8}>
          {airport.thermalData.temperatures.map((row, y) =>
            row.map((temp, x) => {
              const color = temperatureToColor(temp);
              if (color === 'transparent') return null;
              
              const cellSize = airport.thermalData!.cellSize;
              // Transform thermal cell bounds using same transformer as nodes/zones
              const cellBounds = transformer.transformBounds(
                x * cellSize,
                y * cellSize,
                (x + 1) * cellSize,
                (y + 1) * cellSize
              );
              
              return (
                <rect
                  key={`thermal-${x}-${y}`}
                  x={cellBounds.minX}
                  y={cellBounds.minY}
                  width={cellBounds.maxX - cellBounds.minX}
                  height={cellBounds.maxY - cellBounds.minY}
                  fill={color}
                />
              );
            })
          )}
        </g>
      )}

      {/* Zone backgrounds - skip invalid bounds */}
      {transformedZones.map((zone) => {
        const zoneW = zone.maxX - zone.minX;
        const zoneH = zone.maxY - zone.minY;
        // Skip zones with invalid dimensions
        if (zoneW <= 0 || zoneH <= 0 || !isFinite(zone.minX) || !isFinite(zone.minY)) {
          return null;
        }
        const colors = ZONE_COLORS[zone.id] || { fill: 'transparent', stroke: '#666' };
        return (
          <rect
            key={`zone-${zone.id}`}
            x={zone.minX}
            y={zone.minY}
            width={zoneW}
            height={zoneH}
            fill={colors.fill}
            stroke={colors.stroke}
            strokeWidth={0.15}
          />
        );
      })}

      {/* Zone labels - skip invalid bounds */}
      {transformedZones.map((zone) => {
        const zoneW = zone.maxX - zone.minX;
        const zoneH = zone.maxY - zone.minY;
        if (zoneW <= 0 || zoneH <= 0 || !isFinite(zone.minX) || !isFinite(zone.minY)) {
          return null;
        }
        return (
          <text
            key={`zone-label-${zone.id}`}
            x={zone.minX + 0.5}
            y={zone.minY + 1.5}
            fill="currentColor"
            fontSize={1.2}
            fontWeight="bold"
            opacity={0.6}
          >
            {zone.name.toUpperCase()}
          </text>
        );
      })}

      {/* Edges - validate node indices */}
      <g opacity={0.3}>
        {airport.edges.map((edge, i) => {
          // Validate node indices before accessing
          if (edge.from < 0 || edge.from >= transformedNodes.length ||
              edge.to < 0 || edge.to >= transformedNodes.length) {
            return null;
          }
          const from = transformedNodes[edge.from];
          const to = transformedNodes[edge.to];
          if (!from || !to) return null;
          
          // Skip edges involving waypoints if showWaypoints is false
          if (!showWaypoints && (from.type === 'waypoint' || to.type === 'waypoint')) {
            return null;
          }
          
          // One-way edges (drop-off → entrance, security entry → exit) use dashed style
          return (
            <line
              key={`edge-${i}`}
              x1={from.x}
              y1={from.y}
              x2={to.x}
              y2={to.y}
              stroke={edge.oneWay ? '#22c55e' : '#6b7280'}
              strokeWidth={edge.oneWay ? 0.06 : 0.04}
              strokeDasharray={edge.oneWay ? '0.15 0.1' : undefined}
            />
          );
        })}
      </g>

      {/* Nodes */}
      {transformedNodes.map((node) => {
        const isWaypoint = node.type === 'waypoint';
        
        // Skip waypoints if showWaypoints is false
        if (isWaypoint && !showWaypoints) {
          return null;
        }
        
        const color = NODE_COLORS[node.type] || '#6b7280';
        const icon = NODE_ICONS[node.type];
        const isHighlighted = highlightedNodeId === node.id;
        
        return (
          <g key={`node-${node.id}`}>
            {/* Highlight pulse rings */}
            {isHighlighted && (
              <>
                <circle
                  cx={node.x}
                  cy={node.y}
                  r={NODE_VISUAL_RADIUS * 2.5}
                  fill="none"
                  stroke="#fbbf24"
                  strokeWidth={0.1}
                  className="node-highlight-pulse"
                />
                <circle
                  cx={node.x}
                  cy={node.y}
                  r={NODE_VISUAL_RADIUS * 2}
                  fill="none"
                  stroke="#fbbf24"
                  strokeWidth={0.08}
                  opacity={1}
                />
              </>
            )}
            <circle
              cx={node.x}
              cy={node.y}
              r={getNodeRadius(node)}
              fill={isHighlighted ? '#fbbf24' : color}
              opacity={isWaypoint ? 0.15 : (isHighlighted ? 1 : 0.8)}
              className="node-marker"
            />
            {icon && !isWaypoint && (
              <text
                x={node.x}
                y={node.y}
                textAnchor="middle"
                dominantBaseline="central"
                fontSize={0.35}
              >
                {icon}
              </text>
            )}
          </g>
        );
      })}

      {/* Radiator icons */}
      {airport.thermalData?.radiators.map((rad, i) => {
        const cellSize = airport.thermalData!.cellSize;
        // Transform radiator position using same transformer as nodes/zones
        const pos = transformer.transformPoint(
          rad.cellX * cellSize + cellSize / 2,
          rad.cellY * cellSize + cellSize / 2
        );
        
        return (
          <g key={`radiator-${i}`}>
            <circle
              cx={pos.x}
              cy={pos.y}
              r={NODE_VISUAL_RADIUS}
              fill="rgba(239, 68, 68, 0.3)"
              stroke="rgba(239, 68, 68, 0.6)"
              strokeWidth={0.05}
            />
            <text
              x={pos.x}
              y={pos.y}
              textAnchor="middle"
              dominantBaseline="central"
              fontSize={0.35}
            >
              🔥
            </text>
          </g>
        );
      })}

      {/* Agents - rendered from pre-filtered list (arrived, not boarded, not missed) */}
      {agents.map((agent) => {
        const isSelected = agent.id === selectedAgentId;
        const color = getAgentColor(agent);
        const isWalking = agent.walking?.active;
        
        // Transform agent position
        const agentPos = transformer.transformPoint(agent.posX, agent.posY);
        
        // Validate walking path node indices and get transformed positions
        const fromNode = isWalking && agent.walking.fromNode >= 0 && agent.walking.fromNode < transformedNodes.length
          ? transformedNodes[agent.walking.fromNode]
          : null;
        const toNode = isWalking && agent.walking.toNode >= 0 && agent.walking.toNode < transformedNodes.length
          ? transformedNodes[agent.walking.toNode]
          : null;
        
        return (
          <g
            key={`agent-${episode}-${agent.id}`}
            onClick={() => onSelectAgent(isSelected ? null : agent.id)}
            style={{ cursor: 'pointer' }}
          >
            {/* Walking path indicator */}
            {isWalking && !agent.done && fromNode && toNode && (
              <line
                x1={fromNode.x}
                y1={fromNode.y}
                x2={toNode.x}
                y2={toNode.y}
                stroke={color}
                strokeWidth={0.015}
                strokeDasharray="0.1 0.05"
                opacity={0.5}
              />
            )}
            <circle
              cx={agentPos.x}
              cy={agentPos.y}
              r={isSelected ? NODE_VISUAL_RADIUS * 0.7 : NODE_VISUAL_RADIUS * 0.5}
              fill={color}
              stroke={isSelected ? '#fff' : 'transparent'}
              strokeWidth={isSelected ? 0.05 : 0}
              className="agent-dot"
              opacity={agent.done ? 0.4 : 1}
              style={{ transition: agentTransition }}
            />
            {isSelected && (
              <circle
                cx={agentPos.x}
                cy={agentPos.y}
                r={NODE_VISUAL_RADIUS * 1.3}
                fill="transparent"
                stroke={color}
                strokeWidth={0.05}
                opacity={0.5}
                style={{ transition: agentTransition }}
              />
            )}
          </g>
        );
      })}
      </svg>
    </div>
  );
}
