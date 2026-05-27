package api

func attachWorkoutTargets(workouts []WorkoutSummary) {
	for i := range workouts {
		attachWorkoutTarget(&workouts[i])
	}
}

func attachWorkoutTarget(workout *WorkoutSummary) {
	if workout == nil || len(workout.Structure) == 0 {
		return
	}
	workout.Targets = parseWorkoutTargets(workout.Structure)
}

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
			Type:            "repetition",
			Reps:            repetitionCount(block),
			DurationSeconds: durationFromBlock(block),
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

	step := WorkoutTargetStep{
		Type:            defaultString(blockType, "step"),
		Name:            stringPtrFromAny(block["name"]),
		DurationSeconds: durationFromBlock(block),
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
	return WorkoutTargetStep{
		Type:            child.Type,
		Name:            child.Name,
		DurationSeconds: child.DurationSeconds,
		IntensityMin:    child.IntensityMin,
		IntensityMax:    child.IntensityMax,
		CadenceMin:      child.CadenceMin,
		CadenceMax:      child.CadenceMax,
		IntensityClass:  child.IntensityClass,
		OpenDuration:    child.OpenDuration,
		Targets:         child.Targets,
	}, true
}

func parseWorkoutTargetChildStep(raw map[string]any, fallbackDuration *int) (WorkoutTargetChild, bool) {
	step := WorkoutTargetChild{
		Type:            defaultString(stringFromAny(raw["type"]), "step"),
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

func asMap(value any) (map[string]any, bool) {
	m, ok := value.(map[string]any)
	return m, ok
}

func asSlice(value any) ([]any, bool) {
	s, ok := value.([]any)
	return s, ok
}

func stringPtrFromAny(value any) *string {
	s := stringFromAny(value)
	if s == "" {
		return nil
	}
	return &s
}

func stringFromAny(value any) string {
	s, ok := value.(string)
	if !ok {
		return ""
	}
	return s
}

func boolPtrFromAny(value any) *bool {
	b, ok := value.(bool)
	if !ok {
		return nil
	}
	return &b
}

func intPtrFromAny(value any) *int {
	n, ok := numberFromAny(value)
	if !ok {
		return nil
	}
	i := int(n)
	return &i
}

func floatPtrFromAny(value any) *float64 {
	n, ok := numberFromAny(value)
	if !ok {
		return nil
	}
	return &n
}

func numberFromAny(value any) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case int32:
		return float64(v), true
	default:
		return 0, false
	}
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
