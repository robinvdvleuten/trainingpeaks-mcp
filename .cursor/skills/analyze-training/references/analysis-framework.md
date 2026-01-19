# Training Analysis Framework

This reference document provides detailed methodology for analyzing TrainingPeaks workout data.

## Analysis Checklist

Before presenting analysis, ensure these elements are covered:

### Essential Data Points

- [ ] Workout type and sport identified
- [ ] Duration and distance recorded
- [ ] TSS and IF calculated/retrieved
- [ ] Zone data available for context
- [ ] Current fitness metrics (CTL/ATL/TSB) gathered
- [ ] **FIT file data retrieved for temporal analysis**

### Analysis Components

- [ ] Basic workout summary provided
- [ ] **Temporal analysis (how metrics changed over time)**
- [ ] Intensity compared to athlete's zones
- [ ] Performance metrics highlighted
- [ ] **Pacing/execution assessment**
- [ ] Context within training plan discussed
- [ ] Actionable recommendations given

---

## Metric Interpretation Guide

### Training Stress Score (TSS)

TSS quantifies overall workout stress. Guidelines for interpretation:

| TSS Range | Recovery Time | Workout Type |
|-----------|---------------|--------------|
| <150 | Low, ~24h | Easy/Recovery |
| 150-300 | Medium, 24-48h | Moderate endurance |
| 300-450 | High, 48-72h | Hard workout |
| >450 | Very high, 72h+ | Epic/Race |

### Intensity Factor (IF)

IF shows effort level relative to threshold. Typical values:

| IF | Interpretation |
|----|----------------|
| <0.75 | Recovery/Easy |
| 0.75-0.85 | Endurance |
| 0.85-0.95 | Tempo/Sweet Spot |
| 0.95-1.05 | Threshold |
| 1.05-1.15 | VO2max |
| >1.15 | Anaerobic |

### Variability Index (VI)

VI = Normalized Power / Average Power

| VI | Interpretation |
|----|----------------|
| <1.05 | Very steady (time trial, trainer) |
| 1.05-1.10 | Steady (flat road ride) |
| 1.10-1.20 | Moderate variability (rolling terrain) |
| >1.20 | High variability (crit, mountain) |

---

## Zone Analysis

### Power Zones (Cycling)

Standard 7-zone model based on FTP:

| Zone | % FTP | Purpose | Feel |
|------|-------|---------|------|
| 1 | <55% | Active Recovery | Very easy |
| 2 | 55-75% | Endurance | Conversational |
| 3 | 75-90% | Tempo | Comfortably hard |
| 4 | 90-105% | Threshold | Hard but sustainable |
| 5 | 105-120% | VO2max | Very hard |
| 6 | 120-150% | Anaerobic | Extremely hard |
| 7 | >150% | Neuromuscular | All-out |

### Heart Rate Zones

Standard 5-zone model based on LTHR:

| Zone | % LTHR | Purpose |
|------|--------|---------|
| 1 | <81% | Recovery |
| 2 | 81-89% | Aerobic |
| 3 | 90-95% | Tempo |
| 4 | 96-100% | Sub-threshold |
| 5a | 100-102% | Threshold |
| 5b | 103-106% | VO2max |
| 5c | >106% | Anaerobic |

### Pace Zones (Running)

Based on threshold pace:

| Zone | Description | Purpose |
|------|-------------|---------|
| 1 | Recovery | Easy running |
| 2 | Aerobic | Base building |
| 3 | Tempo | Lactate clearance |
| 4 | Threshold | Race-specific |
| 5 | VO2max | Top-end speed |

---

## Power Profile Analysis

When analyzing power peaks, compare to historical data:

### Duration Categories

**Sprint (≤30s):**
- 5s peak: Pure neuromuscular power
- 10s peak: Acceleration capacity
- 20-30s peak: Anaerobic capacity

**Short (1-5min):**
- 1min peak: Anaerobic/VO2max transition
- 2min peak: VO2max indicator
- 5min peak: MAP (Maximal Aerobic Power)

**Medium (10-30min):**
- 10min peak: VO2max power
- 20min peak: FTP estimator
- 30min peak: Sub-threshold capacity

**Long (>30min):**
- 60min peak: True threshold
- 90min peak: Endurance power

### PR Detection

When a workout contains new peaks:
1. Highlight the achievement prominently
2. Compare to previous best
3. Explain what the improvement means
4. Suggest how to build on the progress

---

## Training Load Context

### Fitness Phases

Interpret workouts based on training phase:

**Base Phase (High CTL target, positive TSB ok):**
- Focus on endurance and aerobic development
- Moderate intensity, higher volume
- TSB can be slightly positive

**Build Phase (Rising CTL, TSB slightly negative):**
- Introducing intensity
- Mix of endurance and hard efforts
- TSB typically -10 to -20

**Peak Phase (Maintain CTL, TSB rising):**
- Reducing volume, maintaining intensity
- TSB rising toward race day
- Target TSB +10 to +25 for race

**Recovery Phase (CTL dropping, TSB positive):**
- Low stress workouts only
- Let body adapt
- TSB very positive

### Training Stress Balance Guidelines

| TSB | State | Recommendation |
|-----|-------|----------------|
| >25 | Very fresh | Ready for A race |
| 10-25 | Fresh | Ready to perform |
| 0-10 | Neutral | Normal training |
| -10-0 | Slightly fatigued | Building fitness |
| -30 to -10 | Fatigued | Hard training block |
| <-30 | Very fatigued | Risk of overtraining |

---

## Temporal Analysis (The Graph View)

Averages hide the story. Temporal analysis reveals what actually happened during the workout.

### Why Temporal Analysis Matters

Consider two 1-hour rides, both averaging 200W:

**Ride A (Steady):**
```
Power: ████████████████████████████████ 200W throughout
       0min                          60min
```

**Ride B (Fade):**
```
Power: ████████████████████
       ████████████████
       ████████████
       ████████
       0min              60min
       260W → 140W fade
```

Both show "200W average" but tell completely different stories. Ride B indicates pacing or fueling problems.

### FIT File Record Analysis

FIT files contain timestamped records (typically every 1 second). Key fields:

| Field | Use |
|-------|-----|
| `timestamp` | When the data point was recorded |
| `power` | Instantaneous power (watts) |
| `heartRate` | Heart rate (bpm) |
| `speed` | Speed (m/s) |
| `cadence` | Pedaling/running cadence (rpm/spm) |
| `altitude` | Elevation (meters) |
| `distance` | Cumulative distance |

### Segmentation Strategies

#### 1. Time-Based Quarters

Divide workout into 4 equal time segments:

```
Segment Analysis (2hr ride):
┌─────────────────────────────────────────────────────┐
│ Q1 (0-30min)  │ Avg: 235W │ HR: 145 │ Cad: 88     │
│ Q2 (30-60min) │ Avg: 230W │ HR: 150 │ Cad: 86     │ ← stable
│ Q3 (60-90min) │ Avg: 218W │ HR: 156 │ Cad: 82     │ ← fade begins
│ Q4 (90-120min)│ Avg: 195W │ HR: 162 │ Cad: 78     │ ← significant decline
└─────────────────────────────────────────────────────┘
Pattern: Progressive fade with cardiac drift and cadence drop
```

#### 2. Lap-Based Analysis

For structured workouts, analyze each lap:

```
Interval Session (5x5min @ threshold):
┌──────────────────────────────────────────────────────────────┐
│ Lap │ Type     │ Power │ Target │ HR    │ Assessment         │
├──────────────────────────────────────────────────────────────┤
│ 1   │ Warmup   │ 150W  │ --     │ 125   │ ✓ Good warmup     │
│ 2   │ Interval │ 285W  │ 280W   │ 168   │ ✓ On target       │
│ 3   │ Recovery │ 120W  │ <150W  │ 135   │ ✓ Good recovery   │
│ 4   │ Interval │ 282W  │ 280W   │ 172   │ ✓ Consistent      │
│ 5   │ Recovery │ 125W  │ <150W  │ 140   │ ✓ Adequate        │
│ 6   │ Interval │ 275W  │ 280W   │ 175   │ ⚠ Slight fade     │
│ 7   │ Recovery │ 130W  │ <150W  │ 148   │ ⚠ HR not dropping │
│ 8   │ Interval │ 268W  │ 280W   │ 178   │ ⚠ 4% below target │
│ 9   │ Recovery │ 135W  │ <150W  │ 152   │ ⚠ Incomplete recovery│
│ 10  │ Interval │ 255W  │ 280W   │ 180   │ ❌ 9% below target │
│ 11  │ Cooldown │ 140W  │ --     │ 145   │ ✓ Proper cooldown │
└──────────────────────────────────────────────────────────────┘

Diagnosis: Classic interval fade pattern. First 2 intervals strong,
progressive decline after. Possible causes:
- Started too hard (285W vs 280W target)
- Insufficient recovery between intervals
- Overall fatigue coming into session
```

#### 3. Distance-Based Splits (Running)

Analyze per-kilometer pace:

```
10K Run Analysis:
┌────────────────────────────────────────────────┐
│ km  │ Pace   │ HR  │ Δ from avg │ Pattern     │
├────────────────────────────────────────────────┤
│ 1   │ 4:45   │ 158 │ -0:10      │ ⚡ Fast start │
│ 2   │ 4:50   │ 165 │ -0:05      │ Still quick  │
│ 3   │ 4:55   │ 168 │ ±0:00      │ At pace      │
│ 4   │ 4:58   │ 170 │ +0:03      │ → Slowing    │
│ 5   │ 5:02   │ 172 │ +0:07      │ → Fade       │
│ 6   │ 5:08   │ 174 │ +0:13      │ ⚠ Struggling │
│ 7   │ 5:05   │ 175 │ +0:10      │ Recovered?   │
│ 8   │ 5:12   │ 176 │ +0:17      │ ⚠ Deep fade  │
│ 9   │ 5:10   │ 177 │ +0:15      │ Grinding     │
│ 10  │ 4:48   │ 182 │ -0:07      │ ⚡ Kick       │
└────────────────────────────────────────────────┘
Avg: 4:55/km | Pattern: Positive split with late kick
```

### Key Patterns to Identify

#### Cardiovascular Drift (Decoupling)

HR rises while power/pace stays constant. Calculate Efficiency Factor (EF):

```
EF = Power / Heart Rate  (or Pace / Heart Rate for running)

First Half:  230W / 145bpm = 1.59
Second Half: 225W / 158bpm = 1.42

Decoupling = (1.59 - 1.42) / 1.59 = 10.7%
```

| Decoupling | Interpretation |
|------------|----------------|
| <5% | Well-trained aerobic system |
| 5-10% | Normal for hard efforts |
| >10% | Aerobic limiters, dehydration, or overheated |

#### Power/Pace Fade Analysis

Calculate the fade percentage:

```
Fade % = (First Half Avg - Second Half Avg) / First Half Avg × 100

Example: 240W first half, 210W second half
Fade = (240 - 210) / 240 × 100 = 12.5% fade
```

| Fade % | Assessment |
|--------|------------|
| <3% | Excellent pacing |
| 3-5% | Good pacing |
| 5-10% | Moderate fade - review pacing/nutrition |
| >10% | Significant fade - pacing or fueling issue |

#### Split Analysis

| Split Type | Description | When It's Good |
|------------|-------------|----------------|
| **Negative Split** | Second half faster | Racing, building confidence |
| **Even Split** | Consistent throughout | Time trials, steady efforts |
| **Positive Split** | First half faster | Sometimes unavoidable (hills) |

### Temporal Visualization Formats

#### ASCII Line Graph

```
Power Trend (1hr, 10-min segments):
      │
260W  │     ▄▄
      │   ▄████
240W  │ ▄██████▄▄
      │██████████▄▄
220W  │████████████▄▄
      │██████████████▄▄
200W  │████████████████▄▄
      │
      └────────────────────────
        10  20  30  40  50  60 min
        
Trend: -40W fade over 60 minutes (0.67W/min decline)
```

#### Sparkline Style

```
Power:    ▁▂▅▆▇▇▆▅▄▃▂▁  (peak mid-ride, fade at end)
HR:       ▁▂▃▄▅▆▆▇▇██  (continuous rise = drift)
Cadence:  ████▇▇▆▆▅▅▄▃  (declining = fatigue)
```

#### Timeline Narrative

```
📈 Workout Timeline:
├─ 0:00-0:15  │ Warmup ✓ Progressive build, HR 120→145
├─ 0:15-0:30  │ Strong ✓ Hitting targets, power 250W, HR stable 155
├─ 0:30-0:45  │ Solid ✓ Maintained effort, slight HR rise to 160  
├─ 0:45-1:00  │ ⚠️ Fade │ Power dropping to 235W, HR up to 168
├─ 1:00-1:15  │ ⚠️ Struggle │ Power 215W despite HR 172
└─ 1:15-1:30  │ ❌ Bonk │ Power crashed to 180W, HR 165 (dropping = exhaustion)

Key Moment: 45-minute mark - this is where the workout changed.
Likely cause: Glycogen depletion (no nutrition mentioned after 30min)
```

### Advanced Temporal Metrics

#### Rolling Averages

Smooth noisy data by calculating rolling averages:

- 30-second rolling power: Smooths sprint spikes
- 5-minute rolling power: Shows sustained effort trends
- Compare rolling avg to overall avg to find strong/weak periods

#### Time Above/Below Targets

```
Threshold intervals (target: 275-285W):
├─ Time in range:   18:45 (75%)
├─ Time above 285W:  2:30 (10%) ← went too hard
└─ Time below 275W:  3:45 (15%) ← couldn't hold

Distribution suggests starting too hard, then fading.
```

#### Quadrant Analysis (Cycling)

Plot cadence vs power to understand pedaling patterns:

```
                High Cadence
                    │
    Q2: Spinning    │    Q1: Fast & Powerful
    (Low power,     │    (High power, high cadence)
     high cadence)  │    IDEAL for most efforts
                    │
────────────────────┼────────────────────
                    │
    Q3: Coasting    │    Q4: Grinding
    (Low power,     │    (High power, low cadence)
     low cadence)   │    MUSCULAR stress
                    │
                Low Cadence

Time distribution across quadrants reveals riding style and fatigue.
```

---

## Analysis Templates

### Quick Analysis (Summary)

```
**[Sport] - [Date]**: [Duration], [Distance]
TSS [X] | IF [X] | [Key observation]
Form: CTL [X] / ATL [X] / TSB [X]
```

### Interval Workout Analysis

When analyzing structured workouts with intervals:

1. **Interval Summary**
   - Number of intervals
   - Target vs actual power/pace
   - Rest periods adequate?

2. **Interval Progression**
   - Positive/negative/even split
   - Fade in later intervals?
   - HR drift during intervals?

3. **Recovery Quality**
   - HR recovery between intervals
   - Power/pace in rest periods

### Endurance Workout Analysis

For longer steady rides/runs:

1. **Pacing Analysis**
   - Even pacing or fading?
   - Appropriate intensity for goals?

2. **Fueling Indicators**
   - Power fade in final hour?
   - HR creep despite steady power?

3. **Aerobic Development**
   - Time in Z2 appropriate?
   - Avoided going too hard?

### Full Temporal Analysis Template

```markdown
## Workout Analysis: [Title] - [Date]

### Summary
- **Type:** [Sport]
- **Duration:** [Time] | **Distance:** [Dist]
- **TSS:** [X] | **IF:** [X.XX] | **NP:** [X]W

### Workout Timeline

📈 **How the ride/run unfolded:**

[ASCII chart or timeline visualization here]

| Segment | Time | Avg Power | Avg HR | Pace/Speed | Notes |
|---------|------|-----------|--------|------------|-------|
| Q1 | 0:00-X:XX | XXX W | XXX | X:XX | [observation] |
| Q2 | X:XX-X:XX | XXX W | XXX | X:XX | [observation] |
| Q3 | X:XX-X:XX | XXX W | XXX | X:XX | [observation] |
| Q4 | X:XX-X:XX | XXX W | XXX | X:XX | [observation] |

**Split Analysis:**
- First Half: XXX W avg, XXX bpm
- Second Half: XXX W avg, XXX bpm  
- Fade: X.X% | Decoupling: X.X%
- Pattern: [Negative/Even/Positive split]

### Key Observations

✓ **What went well:**
- [Specific observation with data]

⚠️ **Areas of concern:**
- [Specific issue with where in workout it occurred]

📍 **Critical moments:**
- At [time], [what happened and why it matters]

### Pacing Assessment

[Detailed analysis of how effort was distributed]

### Recommendations

Based on the temporal analysis:
1. [Specific actionable recommendation]
2. [Pacing adjustment for next time]
3. [Training focus area]
```

---

## Communication Guidelines

### Tone

- Encouraging but honest
- Data-driven with context
- Actionable recommendations

### Avoid

- Overly technical jargon without explanation
- Criticism without constructive feedback
- Assumptions without data

### Include

- Specific numbers with interpretation
- Comparison to historical data when available
- Clear next steps or recommendations
