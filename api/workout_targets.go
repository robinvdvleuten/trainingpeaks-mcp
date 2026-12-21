package api

import "cmp"

func parseWorkoutTargets(structure map[string]any) *WorkoutTargets {
	rawBlocks, ok := asSlice(structure["structure"])
	if !ok || len(rawBlocks) == 0 {
		return nil
	}

	targets := &WorkoutTargets{
		PrimaryIntensityMetric:        stringPtrFromAny(structure["primaryIntensityMetric"]),
		PrimaryLengthMetric:           stringPtrFromAny(structure["primaryLengthMetric"]),
		PrimaryIntensityTargetOrRange: stringPtrFromAny(structure["primaryIntensityTargetOrRange"]),
	}

	for _, rawBlock := range rawBlocks {
		block, ok := asMap(rawBlock)
		if !ok {
			continue
		}
		step, ok := parseWorkoutTargetBlock(block)
		if !ok {
			continue
		}
		targets.Steps = append(targets.Steps, step)
	}
	if len(targets.Steps) == 0 {
		return nil
	}

	if duration, ok := workoutTargetStepsDuration(targets.Steps); ok {
		targets.TotalDurationSeconds = &duration
	}

	return targets
}

func parseWorkoutTargetBlock(block map[string]any) (WorkoutTargetStep, bool) {
	blockType := stringFromAny(block["type"])
	rawSteps, _ := asSlice(block["steps"])

	if blockType == "repetition" {
		step := WorkoutTargetStep{
			WorkoutTargetChild: WorkoutTargetChild{Type: "repetition", DurationSeconds: durationFromBlock(block)},
			Reps:               repetitionCount(block),
		}
		if name := stringPtrFromAny(block["name"]); name != nil {
			step.Name = name
		}
		for _, rawInner := range rawSteps {
			inner, ok := asMap(rawInner)
			if !ok {
				continue
			}
			innerStep, ok := parseWorkoutTargetChildStep(inner, nil)
			if ok {
				step.Steps = append(step.Steps, innerStep)
			}
		}
		if len(step.Steps) == 0 {
			return WorkoutTargetStep{}, false
		}
		return step, true
	}

	if len(rawSteps) == 1 {
		inner, ok := asMap(rawSteps[0])
		if !ok {
			return WorkoutTargetStep{}, false
		}
		return parseWorkoutTargetInnerStep(inner, durationFromBlock(block))
	}

	step := WorkoutTargetStep{WorkoutTargetChild: WorkoutTargetChild{
		Type:            cmp.Or(blockType, "step"),
		Name:            stringPtrFromAny(block["name"]),
		DurationSeconds: durationFromBlock(block),
	}}
	for _, rawInner := range rawSteps {
		inner, ok := asMap(rawInner)
		if !ok {
			continue
		}
		innerStep, ok := parseWorkoutTargetChildStep(inner, nil)
		if ok {
			step.Steps = append(step.Steps, innerStep)
		}
	}
	if step.Name == nil && step.DurationSeconds == nil && len(step.Steps) == 0 {
		return WorkoutTargetStep{}, false
	}

	return step, true
}

func parseWorkoutTargetInnerStep(raw map[string]any, fallbackDuration *int) (WorkoutTargetStep, bool) {
	child, ok := parseWorkoutTargetChildStep(raw, fallbackDuration)
	if !ok {
		return WorkoutTargetStep{}, false
	}
	return WorkoutTargetStep{WorkoutTargetChild: child}, true
}

func parseWorkoutTargetChildStep(raw map[string]any, fallbackDuration *int) (WorkoutTargetChild, bool) {
	step := WorkoutTargetChild{
		Type:            cmp.Or(stringFromAny(raw["type"]), "step"),
		Name:            stringPtrFromAny(raw["name"]),
		DurationSeconds: durationFromLength(raw["length"]),
		IntensityClass:  stringPtrFromAny(raw["intensityClass"]),
		OpenDuration:    boolPtrFromAny(raw["openDuration"]),
	}
	if step.DurationSeconds == nil {
		step.DurationSeconds = fallbackDuration
	}

	rawTargets, _ := asSlice(raw["targets"])
	for _, rawTarget := range rawTargets {
		target, ok := parseWorkoutTargetRange(rawTarget)
		if !ok {
			continue
		}
		if target.Unit != nil && *target.Unit == "roundOrStridePerMinute" {
			step.CadenceMin = target.MinValue
			step.CadenceMax = target.MaxValue
		} else if target.Unit == nil && step.IntensityMin == nil && step.IntensityMax == nil {
			step.IntensityMin = target.MinValue
			step.IntensityMax = target.MaxValue
		}
		step.Targets = append(step.Targets, target)
	}

	if step.Name == nil && step.DurationSeconds == nil && len(step.Targets) == 0 {
		return WorkoutTargetChild{}, false
	}

	return step, true
}

func parseWorkoutTargetRange(raw any) (WorkoutTargetRange, bool) {
	targetMap, ok := asMap(raw)
	if !ok {
		return WorkoutTargetRange{}, false
	}
	target := WorkoutTargetRange{
		Unit:     stringPtrFromAny(targetMap["unit"]),
		MinValue: floatPtrFromAny(targetMap["minValue"]),
		MaxValue: floatPtrFromAny(targetMap["maxValue"]),
	}
	if target.Unit == nil && target.MinValue == nil && target.MaxValue == nil {
		return WorkoutTargetRange{}, false
	}
	return target, true
}

func repetitionCount(block map[string]any) *int {
	length, ok := asMap(block["length"])
	if !ok || stringFromAny(length["unit"]) != "repetition" {
		return nil
	}
	return intPtrFromAny(length["value"])
}

func durationFromBlock(block map[string]any) *int {
	begin, beginOK := numberFromAny(block["begin"])
	end, endOK := numberFromAny(block["end"])
	if beginOK && endOK && end >= begin {
		duration := int(end - begin)
		return &duration
	}
	return durationFromLength(block["length"])
}

func durationFromLength(raw any) *int {
	length, ok := asMap(raw)
	if !ok || stringFromAny(length["unit"]) != "second" {
		return nil
	}
	return intPtrFromAny(length["value"])
}

func workoutTargetStepsDuration(steps []WorkoutTargetStep) (int, bool) {
	total := 0
	for _, step := range steps {
		if step.DurationSeconds == nil {
			return 0, false
		}
		total += *step.DurationSeconds
	}
	return total, true
}

// WorkoutTargets contains normalized planned workout targets derived from structure.
type WorkoutTargets struct {
	PrimaryIntensityMetric        *string             `json:"primaryIntensityMetric,omitempty"`
	PrimaryLengthMetric           *string             `json:"primaryLengthMetric,omitempty"`
	PrimaryIntensityTargetOrRange *string             `json:"primaryIntensityTargetOrRange,omitempty"`
	TotalDurationSeconds          *int                `json:"totalDurationSeconds,omitempty"`
	Steps                         []WorkoutTargetStep `json:"steps,omitempty"`
}

// WorkoutTargetStep is a normalized planned workout step or repetition block.
type WorkoutTargetStep struct {
	WorkoutTargetChild
	Reps  *int                 `json:"reps,omitempty"`
	Steps []WorkoutTargetChild `json:"steps,omitempty"`
}

// WorkoutTargetChild is a planned step: a top-level step's own fields, or a
// non-recursive child step inside a repetition block.
type WorkoutTargetChild struct {
	Type            string               `json:"type"`
	Name            *string              `json:"name,omitempty"`
	DurationSeconds *int                 `json:"durationSeconds,omitempty"`
	IntensityMin    *float64             `json:"intensityMin,omitempty"`
	IntensityMax    *float64             `json:"intensityMax,omitempty"`
	CadenceMin      *float64             `json:"cadenceMin,omitempty"`
	CadenceMax      *float64             `json:"cadenceMax,omitempty"`
	IntensityClass  *string              `json:"intensityClass,omitempty"`
	OpenDuration    *bool                `json:"openDuration,omitempty"`
	Targets         []WorkoutTargetRange `json:"targets,omitempty"`
}

// WorkoutTargetRange is one target range from a planned workout step.
type WorkoutTargetRange struct {
	Unit     *string  `json:"unit,omitempty"`
	MinValue *float64 `json:"minValue,omitempty"`
	MaxValue *float64 `json:"maxValue,omitempty"`
}
