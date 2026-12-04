# 3D Airport Visualization Plan

## Overview
Add a 3D visualization mode using React Three Fiber with FBX character models, Mixamo animations, PBR textured floors/walls with openings, and placeholder POI geometry. Includes 2D/3D toggle switch.

## Architecture

```mermaid
graph TB
    subgraph app [App.tsx]
        Toggle[2D/3D Toggle]
    end
    
    subgraph views [View Layer]
        MapView2D[MapView - SVG]
        MapView3D[MapView3D - R3F Canvas]
    end
    
    subgraph scene [3D Scene]
        Floor[Floor - PBR tiled per zone]
        Walls[Walls - 3m PBR with openings]
        POIs[POI Placeholders]
        Agents[Agent3D components]
        Camera[Isometric Camera]
    end
    
    subgraph loaders [Asset Loaders]
        CharLoader[useCharacterModels - FBX]
        AnimLoader[useAnimationClips - FBX]
        TexLoader[useFloorTextures - PBR]
    end
    
    Toggle --> MapView2D
    Toggle --> MapView3D
    MapView3D --> Floor
    MapView3D --> Walls
    MapView3D --> POIs
    MapView3D --> Agents
    MapView3D --> Camera
    Agents --> CharLoader
    Agents --> AnimLoader
    Floor --> TexLoader
```

## Scale Constants

All 3D positioning uses these scale factors:

```typescript
// web/src/lib/constants.ts
export const MAP_SCALE = 0.1;        // 1 map unit = 10cm in world
export const CHARACTER_SCALE = 0.01; // Mixamo cm to world meters
export const WALL_HEIGHT = 3;        // 3 meters
export const GAP_WIDTH = 3;          // Opening width in meters
```

| Item | Map Units | World Meters |
|------|-----------|--------------|
| Airport width | ~880 | ~88m |
| Airport depth | ~320 | ~32m |
| Wall height | - | 3m |
| Adult character (170cm) | - | 1.7m |
| Opening width | ~30 | ~3m |

Coordinate conversion: `worldX = posX * MAP_SCALE`, `worldZ = posY * MAP_SCALE` (Y in 2D becomes Z in 3D)

## Phase 1: Dependencies and Setup

Install in `web/`:
```bash
npm install three @react-three/fiber @react-three/drei
npm install -D @types/three
```

Create constants file: `web/src/lib/constants.ts`

Assets in place:
- Characters: `web/public/assets/models/characters/{gender}-{age}-{nn}.fbx`
- Animations: `web/public/assets/models/animations/*.fbx`
- Floor: `web/public/assets/textures/floor/rectangle-polished-tile_*.png`
- Wall: `web/public/assets/textures/wall/fiber-textured-wall1_*.png`

## Phase 2: Core 3D Scene

### 2.1 MapView3D Canvas
New: `web/src/components/MapView3D.tsx`
- R3F Canvas with orthographic camera
- Ambient + directional light with shadows
- Click handler for agent selection via raycasting
- Receives same props as MapView (airport, agents, selectedAgentId)

### 2.2 Isometric Camera
New: `web/src/components/three/CameraRig.tsx`
- OrthographicCamera at 45-degree isometric angle
- OrbitControls: pan enabled, zoom clamped, rotation constrained to keep isometric feel
- Auto-fit to airport bounds on load

## Phase 3: Environment

### 3.1 Floor Renderer
New: `web/src/components/three/Floor.tsx`
- Load PBR textures: albedo, normal-ogl, roughness, metallic, ao
- Render plane per zone using zone bounds from AirportDTO
- Apply zone color tint:
  - Outside (-1): `#9ca3af` (gray)
  - Landside (0): `#3b82f6` (blue)
  - Airside (1): `#22c55e` (green)
- UV tiling based on zone size

### 3.2 Wall Renderer with Openings
New: `web/src/components/three/Walls.tsx`

Wall boundaries from zone config in `pkg/airport/generate.go`:
```
X=0        X=80       X=430      X=880
|  OUTSIDE | LANDSIDE |  AIRSIDE  |
```

**Wall segments with gaps:**

| Wall | Location | Gap source nodes |
|------|----------|------------------|
| Outside/Landside border | X = ZOutW (80) | `type === 'entrance'` - use node.y |
| Landside/Airside border | X = ZOutW+Z0W (430) | `type === 'security_entry'` - use node.y |
| Airside top | Y = 0 | `type === 'gate'` where node.y < margin - use node.x |
| Airside right | X = max | `type === 'gate'` where node.x > max-margin - use node.y |
| Airside bottom | Y = Z1H | `type === 'gate'` where node.y > Z1H-margin - use node.x |

Algorithm:
1. Collect transition nodes per wall edge
2. Sort by position along wall axis
3. Generate wall mesh segments between gaps (full height openings)

## Phase 4: POI Placeholders
New: `web/src/components/three/POIMarker.tsx`

| Node Type | Shape | Color | Size (meters) |
|-----------|-------|-------|---------------|
| food | Cylinder | `#ef4444` | r=1, h=2 |
| drink | Cylinder | `#3b82f6` | r=0.8, h=1.5 |
| wc | Box | `#a855f7` | 2x2.5x2 |
| urinal | Box | `#a855f7` | 1x1.5x1 |
| bench | Box (low) | `#78716c` | 2x0.5x0.8 |
| gate | Frame | `#06b6d4` | 3x3x0.3 |
| checkin | Counter | `#8b5cf6` | 2x1.2x1 |
| security_entry | Frame | `#f97316` | 2x2.5x0.3 |
| security_exit | Frame | `#f97316` | 2x2.5x0.3 |
| social_spot | Sphere | `#ec4899` | r=0.5 |
| calm_spot | Sphere | `#14b8a6` | r=0.5 |
| smoking_area | Cylinder | `#78716c` | r=0.3, h=1.5 |

## Phase 5: Character System

### 5.1 Character Model Loader
New: `web/src/hooks/useCharacterModels.ts`
- Load FBX files using Three.js FBXLoader
- Pattern: `{gender}-{age}-{variant}.fbx`
- Available: male/female, adult/young (senior fallback to adult)
- Cache loaded models, clone for each agent
- Select variant based on agent demographics + random variant number

### 5.2 Animation Loader
New: `web/src/hooks/useAnimationClips.ts`
- Load all animation FBX files once at startup
- Extract AnimationClip from each

Animation mapping:

| Action | Files | Behavior |
|--------|-------|----------|
| idle/wait | `idle-1` to `idle-6` | Loop, random pick |
| walk | `walk-1` | Loop |
| food | `drink-1` | Loop (reuse drink) |
| drink | `drink-1` | Loop |
| bench | `sit-down-1` -> `sit-idle-*` -> `sit-stand-1` | Sequence |
| social/talk | `talk-1`, `talk-2` | Loop, random |
| calm | `calm-1` to `calm-3` | Loop, random |
| smoke | `smoking-start-1` -> `idle-*` | Once, then idle loop |
| sleep | `sleep-laydown-1` -> `sleep-idle-*` -> `sleep-standup-1` | Sequence |
| pee_ground | `peeontheground` | Loop |
| poo_ground | `pooontheground-crouch-1` -> `pooontheground-idle-1` -> `pooontheground-stand-1` | Sequence |
| security | `arms-up-1` | Once |

### 5.3 Animation State Machine
New: `web/src/lib/AnimationStateMachine.ts`
- Track current animation phase for sequences
- Handle transitions: crossfade 0.2s
- One-shot animations trigger callback on complete
- Sequence animations auto-advance phases

### 5.4 Agent 3D Component
New: `web/src/components/three/Agent3D.tsx`
- Position: `(posX * MAP_SCALE, 0, posY * MAP_SCALE)`
- Scale: `CHARACTER_SCALE` (0.01)
- Rotation: face movement direction (from backend rotation field)
- AnimationMixer bound to character skeleton
- Selection highlight (emissive pulse or outline)

## Phase 6: Integration

### 6.1 App Toggle
Modify: `web/src/App.tsx`
- Add `viewMode: '2d' | '3d'` state (default '2d')
- Toggle button in header
- Conditionally render MapView or MapView3D

### 6.2 Backend: Agent Rotation
Modify: `pkg/server/converter.go`
- Calculate facing direction from walk state (fromNode -> toNode vector)
- Add `Rotation float32` field to AgentDTO (radians, 0 = facing +X)

### 6.3 Type Extensions
Modify: `web/src/types/index.ts`
- Add `rotation: number` to AgentDTO

## File Structure

```
web/
├── public/assets/
│   ├── models/
│   │   ├── characters/*.fbx
│   │   └── animations/*.fbx
│   └── textures/
│       ├── floor/*.png
│       └── wall/*.png
└── src/
    ├── components/
    │   ├── MapView.tsx          # Existing 2D
    │   ├── MapView3D.tsx        # New 3D entry
    │   └── three/
    │       ├── CameraRig.tsx
    │       ├── Floor.tsx
    │       ├── Walls.tsx
    │       ├── POIMarker.tsx
    │       └── Agent3D.tsx
    ├── hooks/
    │   ├── useSimulation.ts     # Existing
    │   ├── useCharacterModels.ts
    │   └── useAnimationClips.ts
    ├── lib/
    │   ├── constants.ts
    │   └── AnimationStateMachine.ts
    └── types/
        └── index.ts             # Extended
```

## TODO Checklist

- [ ] Install Three.js dependencies (three, @react-three/fiber, @react-three/drei)
- [ ] Create lib/constants.ts with MAP_SCALE, CHARACTER_SCALE, WALL_HEIGHT
- [ ] Create MapView3D.tsx with Canvas, lighting, and scene structure
- [ ] Create CameraRig.tsx with isometric OrthographicCamera and controls
- [ ] Create Floor.tsx with PBR textures and zone color tinting
- [ ] Create Walls.tsx with 3m walls and openings at entrances/security/gates
- [ ] Create POIMarker.tsx with placeholder geometry per node type
- [ ] Create useCharacterModels.ts hook for FBX character loading
- [ ] Create useAnimationClips.ts hook for FBX animation loading
- [ ] Create AnimationStateMachine.ts for sequences and transitions
- [ ] Create Agent3D.tsx with model, animations, rotation, selection
- [ ] Add 2D/3D toggle to App.tsx header
- [ ] Add rotation field to AgentDTO in converter.go
- [ ] Extend TypeScript types with rotation field




