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
  fromNode: number;
  toNode: number;
  progress: number;
  totalDist: number;
}

// Agent task
export interface TaskDTO {
  active: boolean;
  action: string;
  targetNode: number;
  remainSec: number;
}

// Agent data
export interface AgentDTO {
  id: number;
  posNode: number;
  zone: number;
  stage: string;
  checkinNode: number;
  secEntry: number;
  gateNode: number;
  planeNode: number;
  flightId: number;
  departAtSec: number;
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
}

// Agent counts summary
export interface AgentCountsDTO {
  total: number;
  active: number;
  boarded: number;
  missed: number;
}

// Full simulation state
export interface StateDTO {
  nowSec: number;
  maxSimSec: number;
  agents: AgentDTO[];
  weather: WeatherDTO;
  metrics: MetricsDTO;
  agentCounts: AgentCountsDTO;
}

// WebSocket message types
export interface WSMessage<T = unknown> {
  type: 'state' | 'episode' | 'agents' | 'airport';
  data: T;
}

// Episode completion message
export interface EpisodeMessage {
  episode: number;
  return: number;
  phase: string;
}

// Control message to server
export interface ControlMessage {
  type: 'speed' | 'pause';
  value: number;
}

