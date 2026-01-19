---
name: analyze-training
description: Analyze TrainingPeaks workout data to provide training insights, performance metrics, and recommendations. This skill should be used when users want to analyze a specific workout/training session, understand their training load, review performance data, or get insights from their TrainingPeaks data.
---

# Analyze Training

## Overview

This skill provides structured analysis of TrainingPeaks workout data, helping athletes understand their training sessions through metrics analysis, performance evaluation, and contextual insights based on training zones and fitness history.

## When to Use

Activate this skill when users ask to:

- "Analyze my ride/run from yesterday"
- "Review my workout from [date]"
- "How did my training session go?"
- "Give me insights on workout [ID]"
- "Break down my [sport] training"
- "What does my training data show?"

## Analysis Workflow

### Step 1: Gather Workout Data

To analyze a workout, first collect the required data using these TrainingPeaks MCP tools:

**If workout ID is known:**

```
get_workout_details(workoutId) → Full workout metrics
get_workout_peaks(workoutId) → PRs achieved in workout
```

**If searching by date:**

```
get_workouts(startDate, endDate) → List workouts in range
→ Then get_workout_details for specific workout
```

**For deep analysis (FIT file data):**

```
download_fit_file(workoutId) → Download raw FIT file
parse_fit_file(filePath) → Extract sessions, laps, records (time-series data)
```

**Important:** For temporal analysis (seeing how metrics change over time), FIT file parsing is essential. The summary metrics only show averages which hide important patterns like fading, pacing issues, or interval execution.

### Step 2: Gather Context

Provide meaningful analysis by gathering athlete context:

```
get_training_zones() → Heart rate, power, and pace zones
get_current_fitness() → Current CTL/ATL/TSB (form)
get_fitness_data(startDate, endDate) → Fitness trend over time
```

### Step 3: Perform Analysis

Structure the analysis using the framework in `references/analysis-framework.md`:

1. **Workout Overview** - Basic stats, type, duration, TSS
2. **Intensity Analysis** - Compare actual vs zones, IF analysis
3. **Performance Metrics** - Power/pace data, peaks achieved
4. **Training Load Context** - How workout fits into training plan
5. **Key Observations** - Notable achievements or concerns
6. **Recommendations** - Recovery needs, future training suggestions

## Analysis Categories

### Cycling Analysis

Focus on these key metrics:

| Metric | Description | Insight |
|--------|-------------|---------|
| **TSS** | Training Stress Score | Workout difficulty |
| **IF** | Intensity Factor | Effort relative to FTP |
| **NP** | Normalized Power | Physiological cost |
| **VI** | Variability Index (NP/Avg) | Steadiness of effort |
| **Avg/Max Power** | Power output | Performance capacity |
| **Power Peaks** | Best efforts by duration | Fitness indicators |

**Zone Distribution:**

- Zone 1-2: Recovery/Endurance
- Zone 3: Tempo
- Zone 4: Threshold (Sweet Spot)
- Zone 5: VO2max
- Zone 6-7: Anaerobic/Neuromuscular

### Running Analysis

Focus on these key metrics:

| Metric | Description | Insight |
|--------|-------------|---------|
| **TSS** | Training Stress Score | Workout difficulty |
| **Pace** | Speed (min/km or min/mi) | Performance level |
| **HR Zones** | Time in each zone | Training distribution |
| **Cadence** | Steps per minute | Running efficiency |
| **Elevation** | Gain/Loss | Course difficulty |
| **Pace Peaks** | Best efforts by distance | Fitness indicators |

### Training Load Analysis

When analyzing training context:

- **CTL (Fitness):** Chronic Training Load - 42-day rolling average TSS
- **ATL (Fatigue):** Acute Training Load - 7-day rolling average TSS
- **TSB (Form):** Training Stress Balance = CTL - ATL
  - Positive TSB (>5): Fresh, ready to perform
  - Near zero (-5 to +5): Maintaining fitness
  - Negative TSB (<-5): Building fitness, fatigued

## Temporal Analysis (The "Graph" View)

Averages can be misleading. A 200W average could mean steady 200W the whole ride, or 300W for the first half and 100W fade. Temporal analysis reveals the true story.

### When to Use Temporal Analysis

Always use FIT file data for:
- Understanding pacing strategy
- Detecting fatigue patterns
- Analyzing interval execution
- Identifying cardiovascular drift
- Evaluating race/event execution

### Data Segmentation Approaches

**1. Lap-Based Analysis**
Use lap data from FIT file for structured workouts:
```
Lap 1: Warm-up → 150W avg, 125bpm
Lap 2: Interval 1 → 280W avg, 165bpm
Lap 3: Recovery → 120W avg, 135bpm
Lap 4: Interval 2 → 275W avg, 168bpm ← slight fade
...
```

**2. Time-Based Segmentation**
Divide workout into equal segments (quarters, thirds, or 10-minute blocks):
```
0-25%:  Avg Power 245W, HR 155
25-50%: Avg Power 242W, HR 158  ← stable
50-75%: Avg Power 235W, HR 162  ← power drop, HR rise = fatigue
75-100%: Avg Power 220W, HR 165 ← significant fade
```

**3. Distance-Based Segmentation**
For running, analyze per-kilometer or per-mile splits.

### Key Temporal Patterns to Identify

| Pattern | What to Look For | Interpretation |
|---------|------------------|----------------|
| **Power/Pace Fade** | Declining output over time | Pacing issue or fitness limitation |
| **HR Drift** | Rising HR at same power/pace | Dehydration, heat, fatigue |
| **Cardiac Decoupling** | HR:Power ratio increasing >5% | Aerobic system stressed |
| **Negative Split** | Faster/stronger second half | Good pacing, strong finish |
| **Positive Split** | Slower/weaker second half | Started too hard |
| **Even Split** | Consistent throughout | Optimal pacing |
| **Interval Fade** | Each interval weaker than last | Work capacity exceeded |
| **Cadence Drop** | Lower cadence over time | Neuromuscular fatigue |

### Temporal Visualization

Present time-series insights using ASCII charts or structured descriptions:

```
Power Over Time (1hr ride, 10-min segments):
──────────────────────────────────────────
250W │     ████
     │ ████████████
200W │ ████████████████████
     │ ████████████████████████
150W │ ████████████████████████████
     │ ████████████████████████████████
     └──────────────────────────────────
       0    10   20   30   40   50   60min

Analysis: Strong start at 240W, settled to 215W (0-30min),
          gradual fade to 195W (30-60min).
          Consider: Started too hard? Nutrition issue?
```

Or as a trend description:
```
📈 Workout Timeline:
├─ 0-15min:  Strong start, 245W, HR building to target
├─ 15-30min: Settled in, 235W steady, HR stable at 158
├─ 30-45min: ⚠️ Power dipping to 220W, HR climbing to 165
└─ 45-60min: ⚠️ Significant fade, 200W avg, HR 170

Diagnosis: Classic positive split with cardiac drift.
           Likely went out too hard or fueling gap.
```

See `references/analysis-framework.md` for detailed temporal analysis methodology.

## Output Format

Structure analysis reports as follows:

```markdown
## Workout Analysis: [Title/Date]

### Summary
- **Type:** [Sport/Subtype]
- **Duration:** [Time]
- **Distance:** [Distance]
- **TSS:** [Value] | **IF:** [Value]

### Workout Timeline (Temporal View)
[ASCII chart or structured timeline showing metrics over duration]
[Segment-by-segment breakdown: quarters or laps]
[Key patterns: fade, drift, splits identified]

### Intensity Breakdown
[Zone distribution chart/table]
[Comparison to planned workout if available]

### Performance Highlights
- [Key metrics]
- [PRs achieved]
- [Notable efforts]

### Pacing & Execution Analysis
- [Split analysis: negative/positive/even]
- [HR:Power coupling assessment]
- [Interval consistency if applicable]
- [Where in the workout things went well/poorly]

### Training Context
- **Current Form:** CTL [X], ATL [Y], TSB [Z]
- **Training Phase:** [Build/Recovery/Peak/etc.]
- [How this workout fits the bigger picture]

### Recommendations
- [Recovery suggestions]
- [Future workout ideas]
- [Pacing strategy adjustments]
- [Areas for improvement]
```

## Resources

### references/

Contains detailed analysis frameworks and zone interpretation guides.

- `analysis-framework.md` - Comprehensive workout analysis methodology

### Notes

- Always request training zones before analyzing zone-based data
- Consider the athlete's current fitness state (TSB) when making recommendations
- Look for workout peaks to identify PR achievements
- Use FIT file parsing for detailed lap-by-lap or interval analysis
- Compare planned vs actual metrics when available
