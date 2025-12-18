import { useState, useEffect, useCallback, useRef } from 'react';
import type { AirportDTO, StateDTO, EpisodeMessage, ControlMessage } from '../types';

interface UseSimulationOptions {
  wsUrl?: string;
  apiUrl?: string;
}

interface SimulationState {
  connected: boolean;
  airport: AirportDTO | null;
  state: StateDTO | null;
  episodes: EpisodeMessage[];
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

  // Connect to WebSocket
  const connect = useCallback(() => {
    if (wsRef.current?.readyState === WebSocket.OPEN) return;

    const ws = new WebSocket(wsUrl);

    ws.onopen = () => {
      console.log('WebSocket connected');
      setSimState((prev) => ({ ...prev, connected: true, error: null }));
      fetchAirport();
    };

    ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data);
        
        switch (msg.type) {
          case 'state':
            setSimState((prev) => ({ ...prev, state: msg.data }));
            break;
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
  }, [wsUrl, fetchAirport]);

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

