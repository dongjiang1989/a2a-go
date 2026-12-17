// Copyright 2025 The A2A Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package utils

import (
	"fmt"
	"testing"

	"github.com/a2aproject/a2a-go/v2/a2a"
)

func textPartsTask(parts int) *a2a.Task {
	ps := make(a2a.ContentParts, parts)
	for i := range ps {
		ps[i] = a2a.NewTextPart("chunk")
	}
	return &a2a.Task{
		ID:        "task-1",
		ContextID: "ctx-1",
		Artifacts: []*a2a.Artifact{{ID: "art-1", Parts: ps}},
		History:   []*a2a.Message{a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart("hi"))},
		Metadata:  map[string]any{"k": "v"},
		Status:    a2a.TaskStatus{State: a2a.TaskStateWorking},
	}
}

func rawTask(size int) *a2a.Task {
	return &a2a.Task{
		ID:        "task-1",
		ContextID: "ctx-1",
		Artifacts: []*a2a.Artifact{{ID: "art-1", Parts: a2a.ContentParts{a2a.NewRawPart(make([]byte, size))}}},
		Status:    a2a.TaskStatus{State: a2a.TaskStateWorking},
	}
}

func multiArtifactTask(artifacts, parts int) *a2a.Task {
	task := textPartsTask(parts)
	for i := 1; i < artifacts; i++ {
		ps := make(a2a.ContentParts, parts)
		for j := range ps {
			ps[j] = a2a.NewTextPart("chunk")
		}
		task.Artifacts = append(task.Artifacts, &a2a.Artifact{ID: a2a.ArtifactID(fmt.Sprintf("art-%d", i)), Parts: ps})
	}
	for i := 0; i < 10; i++ {
		task.History = append(task.History, a2a.NewMessage(a2a.MessageRoleAgent, a2a.NewTextPart("reply")))
	}
	return task
}

type copyFunc func(*a2a.Task) (*a2a.Task, error)

func gobCopy(t *a2a.Task) (*a2a.Task, error) {
	return DeepCopy(t)
}

func benchCopy(b *testing.B, copy copyFunc) {
	shapes := []struct {
		name string
		task func() *a2a.Task
	}{
		{"parts=10", func() *a2a.Task { return textPartsTask(10) }},
		{"parts=100", func() *a2a.Task { return textPartsTask(100) }},
		{"parts=1000", func() *a2a.Task { return textPartsTask(1000) }},
		{"raw=64KiB", func() *a2a.Task { return rawTask(64 << 10) }},
		{"raw=1MiB", func() *a2a.Task { return rawTask(1 << 20) }},
		{"raw=4MiB", func() *a2a.Task { return rawTask(4 << 20) }},
		{"10artifacts x 100parts", func() *a2a.Task { return multiArtifactTask(10, 100) }},
	}
	for _, sh := range shapes {
		b.Run(sh.name, func(b *testing.B) {
			task := sh.task()
			b.ReportAllocs()
			for b.Loop() {
				if _, err := copy(task); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkTaskDeepCopyGob(b *testing.B) {
	benchCopy(b, gobCopy)
}

func BenchmarkTaskClone(b *testing.B) {
	benchCopy(b, (*a2a.Task).Clone)
}

// benchStream simulates the per-event full-task copy of a streaming response:
// each of N artifact-append events copies the whole accumulated task, so the
// total work grows quadratically with the number of events.
func benchStream(b *testing.B, copy copyFunc) {
	for _, events := range []int{100, 500, 1000} {
		b.Run(fmt.Sprintf("events=%d", events), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				task := &a2a.Task{
					ID:        "task-1",
					ContextID: "ctx-1",
					Artifacts: []*a2a.Artifact{{ID: "art-1"}},
					Status:    a2a.TaskStatus{State: a2a.TaskStateWorking},
				}
				for i := 0; i < events; i++ {
					task.Artifacts[0].Parts = append(task.Artifacts[0].Parts, a2a.NewTextPart("delta"))
					cp, err := copy(task)
					if err != nil {
						b.Fatal(err)
					}
					task = cp
				}
			}
		})
	}
}

func BenchmarkStreamDeepCopyGob(b *testing.B) {
	benchStream(b, gobCopy)
}

func BenchmarkStreamClone(b *testing.B) {
	benchStream(b, (*a2a.Task).Clone)
}
