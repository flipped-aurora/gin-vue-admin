package timer

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var job = mockJob{}

type mockJob struct{}

func (job mockJob) Run() {
	mockFunc()
}

func mockFunc() {
	time.Sleep(time.Second)
	fmt.Println("1s...")
}

func TestNewTimerTask(t *testing.T) {
	tm := NewTimerTask()
	_tm := tm.(*timer)

	{
		_, err := tm.AddTaskByFunc("func", "@every 1s", mockFunc, "测试mockfunc")
		assert.Nil(t, err)
		_, ok := _tm.cronList["func"]
		if !ok {
			t.Error("no find func")
		}
	}

	{
		_, err := tm.AddTaskByJob("job", "@every 1s", job, "测试job mockfunc")
		assert.Nil(t, err)
		_, ok := _tm.cronList["job"]
		if !ok {
			t.Error("no find job")
		}
	}

	{
		_, ok := tm.FindCron("func")
		if !ok {
			t.Error("no find func")
		}
		_, ok = tm.FindCron("job")
		if !ok {
			t.Error("no find job")
		}
		_, ok = tm.FindCron("none")
		if ok {
			t.Error("find none")
		}
	}
	{
		tm.Clear("func")
		_, ok := tm.FindCron("func")
		if ok {
			t.Error("find func")
		}
	}
	{
		a := tm.FindCronList()
		b, c := tm.FindCron("job")
		fmt.Println(a, b, c)
	}
}

// 添加失败的任务不应出现在任务列表中
func TestAddTaskWithInvalidSpec(t *testing.T) {
	const cronName, taskName = "invalid", "无效任务"
	adds := map[string]func(tm Timer) error{
		"AddTaskByFunc": func(tm Timer) error {
			_, err := tm.AddTaskByFunc(cronName, "invalid spec", mockFunc, taskName)
			return err
		},
		"AddTaskByFuncWithSecond": func(tm Timer) error {
			_, err := tm.AddTaskByFuncWithSecond(cronName, "invalid spec", mockFunc, taskName)
			return err
		},
		"AddTaskByJob": func(tm Timer) error {
			_, err := tm.AddTaskByJob(cronName, "invalid spec", job, taskName)
			return err
		},
		"AddTaskByJobWithSeconds": func(tm Timer) error {
			_, err := tm.AddTaskByJobWithSeconds(cronName, "invalid spec", job, taskName)
			return err
		},
	}
	for name, add := range adds {
		t.Run(name, func(t *testing.T) {
			tm := NewTimerTask()
			defer tm.Close()
			assert.Error(t, add(tm))
			_, ok := tm.FindTask(cronName, taskName)
			assert.False(t, ok)
		})
	}
}
