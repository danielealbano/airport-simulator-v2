import { useState, useEffect, useCallback, useRef } from 'react';
import type { AirportDTO, StateDTO, EpisodeMessage, ControlMessage, SettingsDTO, PositionUpdateDTO } from '../types';

interface UseSimulationOptions {
  wsUrl?: string;
  apiUrl?: string;
}

interface SimulationState {
  connected: boolean;
  airport: AirportDTO | null;
  state: StateDTO | null;
  episodes: EpisodeMessage[];
  settings: SettingsDTO;
  error: string | null;
}

export function useSimulation(options: UseSimulationOptions = {}) {
  // In development, Vite proxy handles /ws and /api
  // In production, connect directly to the Go server
  const isDev = import.meta.env.DEV;
  const {
    wsUrl = isDev 
      ? `ws://${window.location.host}/ws`
      : `ws://${window.location.hostname}:8080/ws`,
    apiUrl = isDev 
      ? ''  // Use relative URLs with Vite proxy
      : `http://${window.location.hostname}:8080`,
  } = options;

  const [simState, setSimState] = useState<SimulationState>({
    connected: false,
    airport: null,
    state: null,
    episodes: [],
    settings: { walkPath: false, showWaypoints: false },
    error: null,
  });

  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<number | null>(null);

  // Fetch airport data
  const fetchAirport = useCallback(async () => {
    try {
      const response = await fetch(`${apiUrl}/api/airport`);
      if (response.ok) {
        const airport = await response.json();
        setSimState((prev) => ({ ...prev, airport }));
      }
    } catch (err) {
      console.error('Failed to fetch airport:', err);
    }
  }, [apiUrl]);

  // Fetch settings
  const fetchSettings = useCallback(async () => {
    try {
      const response = await fetch(`${apiUrl}/api/settings`);
      if (response.ok) {
        const settings = await response.json();
        setSimState((prev) => ({ ...prev, settings }));
      }
    } catch (err) {
      console.error('Failed to fetch settings:', err);
    }
  }, [apiUrl]);

  // Connect to WebSocket
  const connect = useCallback(() => {
    if (wsRef.current?.readyState === WebSocket.OPEN) return;

    const ws = new WebSocket(wsUrl);

    ws.onopen = () => {
      console.log('WebSocket connected');
      setSimState((prev) => ({ ...prev, connected: true, error: null }));
      fetchAirport();
      fetchSettings();
    };

    ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data);
        
        switch (msg.type) {
          case 'state':
            setSimState((prev) => ({ ...prev, state: msg.data }));
            break;
          case 'positions': {
            // Lightweight position update - merge with existing state
            const posUpdate = msg.data as PositionUpdateDTO;
            setSimState((prev) => {
              if (!prev.state) return prev;
              
              // Create a map of position updates by agent ID
              const posMap = new Map(posUpdate.agents.map(p => [p.id, p]));
              
              // Update agent positions in existing state
              const updatedAgents = prev.state.agents.map(agent => {
                const pos = posMap.get(agent.id);
                if (pos) {
                  return {
                    ...agent,
                    posX: pos.x,
                    posY: pos.y,
                    posNode: pos.n,
                    walking: {
                      ...agent.walking,
                      active: pos.w,
                      progress: pos.p ?? agent.walking.progress,
                    },
                    done: pos.d ?? agent.done,
                    boarded: pos.b ?? agent.boarded,
                  };
                }
                return agent;
              });
              
              return {
                ...prev,
                state: {
                  ...prev.state,
                  nowSec: posUpdate.nowSec,
                  agents: updatedAgents,
                  agentCounts: posUpdate.agentCounts,
                  metrics: posUpdate.metrics,
                },
              };
            });
            break;
          }
          case 'airport':
            // Airport changed (start of new episode)
            setSimState((prev) => ({ ...prev, airport: msg.data }));
            break;
          case 'episode':
            // Episode completed
            setSimState((prev) => ({
              ...prev,
              episodes: [...prev.episodes.slice(-99), msg.data],
            }));
            break;
          case 'settings':
            // Simulation settings received
            setSimState((prev) => ({ ...prev, settings: msg.data }));
            break;
          case 'agents':
            // Partial update (not implemented yet)
            break;
        }
      } catch (err) {
        console.error('Failed to parse message:', err);
      }
    };

    ws.onclose = () => {
      console.log('WebSocket disconnected');
      setSimState((prev) => ({ ...prev, connected: false }));
      
      // Attempt reconnect after 2 seconds
      reconnectTimeoutRef.current = window.setTimeout(() => {
        connect();
      }, 2000);
    };

    ws.onerror = (err) => {
      console.error('WebSocket error:', err);
      setSimState((prev) => ({ ...prev, error: 'Connection error' }));
    };

    wsRef.current = ws;
  }, [wsUrl, fetchAirport, fetchSettings]);

  // Send control message
  const sendControl = useCallback((msg: ControlMessage) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(msg));
    }
  }, []);

  // Control functions
  const pause = useCallback((paused: boolean) => {
    sendControl({ type: 'pause', value: paused ? 1 : 0 });
  }, [sendControl]);

  const setSpeed = useCallback((speed: number) => {
    sendControl({ type: 'speed', value: speed });
  }, [sendControl]);

  // Connect on mount
  useEffect(() => {
    connect();

    return () => {
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current);
      }
      wsRef.current?.close();
    };
  }, [connect]);

  return {
    ...simState,
    pause,
    setSpeed,
    reconnect: connect,
  };
}

