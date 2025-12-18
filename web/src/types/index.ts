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

// Airport map data
export interface AirportDTO {
  nodes: NodeDTO[];
  edges: EdgeDTO[];
  zones: ZoneDTO[];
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
  path?: number[];    // Full path when walk-path mode
  pathIdx: number;    // Current index in path
  fromNode: number;   // Current segment start
  toNode: number;     // Current segment end
  progress: number;   // Progress on current segment
  totalDist: number;
}

// Agent task
export interface TaskDTO {
  active: boolean;
  action: string;
  targetNode: number;
  remainSec: number;
  serviceSec: number;     // Base action duration
  queuePos: number;       // Position in queue (0 = being served)
  queueLen: number;       // Total people in queue
  queueWaitSec: number;   // Estimated wait time for queue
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
  score: number;
  posX: number;
  posY: number;
}

// Weather conditions
export interface WeatherDTO {
  temperature: number;
  rain: number;
  snow: number;
  humidity: number;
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
  weather: WeatherDTO;
  metrics: MetricsDTO;
  agentCounts: AgentCountsDTO;
  stats: EpisodeStatsDTO;  // Real-time episode statistics
}

// Simulation settings
export interface SettingsDTO {
  walkPath: boolean;
  showWaypoints: boolean;
}

// WebSocket message types
export interface WSMessage<T = unknown> {
  type: 'state' | 'episode' | 'agents' | 'airport' | 'settings';
  data: T;
}

// Episode completion message (enhanced with stats and final agents)
export interface EpisodeMessage {
  episode: number;
  return: number;
  phase: string;
  stats: EpisodeStatsDTO;
  finalAgents: AgentDTO[];
}

// Control message to server
export interface ControlMessage {
  type: 'speed' | 'pause';
  value: number;
}
