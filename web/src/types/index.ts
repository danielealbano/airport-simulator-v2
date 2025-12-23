// Node types in the airport graph
export interface NodeDTO {
  id: number;
  zone: number;
  type: string;
  x: number;
  y: number;
  baseServiceSec: number;
  capacity: number;
}

// Edge types in the airport graph
export interface EdgeDTO {
  from: number;
  to: number;
  length: number;
  oneWay: boolean;
}

// Zone bounds for rendering
export interface ZoneDTO {
  id: number;
  name: string;
  minX: number;
  minY: number;
  maxX: number;
  maxY: number;
}

// Radiator (heat source) for thermal visualization
export interface RadiatorDTO {
  cellX: number;
  cellY: number;
  power: number;
  radius: number;
}

// Thermal data for temperature visualization
export interface ThermalDataDTO {
  cellSize: number;
  gridWidth: number;
  gridHeight: number;
  temperatures: number[][];  // 2D grid of temperatures
  radiators: RadiatorDTO[];
}

// Airport map data
export interface AirportDTO {
  nodes: NodeDTO[];
  edges: EdgeDTO[];
  zones: ZoneDTO[];
  thermalData?: ThermalDataDTO;
}

// Agent needs
export interface NeedsDTO {
  hunger: number;
  thirst: number;
  pee: number;
  poo: number;
  tired: number;
  social: number;
  panic: number;
  smoke: number;
}

// Agent walking state
export interface WalkStateDTO {
  active: boolean;
  path?: number[];      // Full path when walk-path mode
  pathIdx: number;      // Current index in path
  fromNode: number;     // Current segment start
  toNode: number;       // Current segment end
  progress: number;     // Progress on current segment
  totalDist: number;
  walkSpeed: number;    // Current walk speed in m/s
  segmentLen: number;   // Length of current segment in meters
  pendingAction: string; // Action to execute on arrival
  pendingTarget: number; // Target node for pending action
}

// Agent task
export interface TaskDTO {
  active: boolean;
  action: string;
  targetNode: number;
  remainSec: number;
  startedAtSec: number;   // When task started (for in-progress visualization)
  serviceSec: number;     // Base action duration
  queuePos: number;       // Position in queue (0 = being served)
  queueLen: number;       // Total people in queue
  queueWaitSec: number;   // Estimated wait time for queue
}

// Timeline entry for completed actions
export interface TimelineEntryDTO {
  action: string;
  startSec: number;
  durationSec: number;
  queueWaitSec: number;
  targetNode: number;
  needsBefore: NeedsDTO;  // Needs when action started
  needsAfter: NeedsDTO;   // Needs after action completed
  scoreBefore: number;    // Score when action started
  scoreAfter: number;     // Score after action completed
  stageAfter: string;
  isIncident: boolean; // true = system-forced incident (pee/poo accident, collapse)
}

// Debug log entry
export interface DebugEntryDTO {
  sec: number;
  msg: string;
}

// Incomplete event (abandoned or failed action)
export interface IncompleteEventDTO {
  action: string;
  targetNode: number;
  atSec: number;
  waitedSec: number;
  reason: 'abandoned' | 'queue_full' | 'incident';
  needsAt: NeedsDTO;
  scoreAfter: number;
}

// Walking event for timeline visualization
export interface WalkingEventDTO {
  action: string;
  targetNode: number;
  startSec: number;
  endSec: number; // 0 if still walking
  needsAt: NeedsDTO;
}

// Agent data
export interface AgentDTO {
  id: number;
  posNode: number;
  zone: number;
  stage: string;
  entranceNode: number;
  checkinNode: number;
  secEntry: number;
  gateNode: number;
  flightId: number;
  departAtSec: number;
  arrivesAtSec: number;
  arrived: boolean;
  needs: NeedsDTO;
  walking: WalkStateDTO;
  task: TaskDTO;
  done: boolean;
  missed: boolean;
  boarded: boolean;
  boardedAtSec: number;
  score: number;
  posX: number;
  posY: number;
  timeline?: TimelineEntryDTO[];
  walkingEvents?: WalkingEventDTO[];
  incompleteEvents?: IncompleteEventDTO[];
  debugLog?: DebugEntryDTO[];
}

// Training metrics
export interface MetricsDTO {
  episode: number;
  totalEpisodes: number;
  phase: string;
  epsilon: number;
  episodeReturn: number;
  decisions: number;
  replayBufferSize: number;
  trainSteps: number;
  avgLoss: number;
}

// Agent counts summary
export interface AgentCountsDTO {
  total: number;
  pending: number;
  active: number;
  boarded: number;
  missed: number;
}

// Episode statistics
export interface EpisodeStatsDTO {
  poiUsage: Record<string, number>;     // node type -> usage count
  actionCounts: Record<string, number>; // action -> count
  queueAbandons: number;                // total queue abandonments
}

// Full simulation state
export interface StateDTO {
  nowSec: number;
  maxSimSec: number;
  agents: AgentDTO[];
  metrics: MetricsDTO;
  agentCounts: AgentCountsDTO;
  stats: EpisodeStatsDTO;  // Real-time episode statistics
}

// Simulation settings
export interface SettingsDTO {
  walkPath: boolean;
  showWaypoints: boolean;
}

// Compact agent position for frequent updates
export interface AgentPositionDTO {
  id: number;
  x: number;   // posX
  y: number;   // posY
  n: number;   // posNode
  w: boolean;  // walking
  p?: number;  // progress (when walking)
  d?: boolean; // done
  b?: boolean; // boarded
}

// Lightweight position update (sent every 50ms)
export interface PositionUpdateDTO {
  nowSec: number;
  agents: AgentPositionDTO[];
  agentCounts: AgentCountsDTO;
  metrics: MetricsDTO;
}

// WebSocket message types
export interface WSMessage<T = unknown> {
  type: 'state' | 'episode' | 'agents' | 'airport' | 'settings' | 'positions';
  data: T;
}

// Episode completion message (enhanced with stats and final agents)
export interface EpisodeMessage {
  episode: number;
  return: number;
  phase: string;
  isEval: boolean;
  stats: EpisodeStatsDTO;
  finalAgents: AgentDTO[];
}

// Control message to server
export interface ControlMessage {
  type: 'speed' | 'pause';
  value: number;
}
