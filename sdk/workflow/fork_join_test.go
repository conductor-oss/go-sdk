package workflow

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestForkTaskDefaultJoinOnLastTaskOfEachBranch(t *testing.T) {
	task := NewForkTask("fork",
		[]TaskInterface{NewSimpleTask("a", "a_ref"), NewSimpleTask("b", "b_ref")},
		[]TaskInterface{NewSimpleTask("c", "c_ref")},
	)

	wfTasks := task.toWorkflowTask()

	assert.Len(t, wfTasks, 2)
	assert.Equal(t, "fork_join", wfTasks[1].TaskReferenceName)
	assert.Equal(t, []string{"b_ref", "c_ref"}, wfTasks[1].JoinOn)
}

func TestForkTaskExplicitJoinKeepsJoinOn(t *testing.T) {
	join := NewJoinTask("my_join", "x_ref")
	task := NewForkTaskWithJoin("fork", join, []TaskInterface{NewSimpleTask("a", "a_ref")})

	wfTasks := task.toWorkflowTask()

	assert.Equal(t, []string{"x_ref"}, wfTasks[1].JoinOn)
}
