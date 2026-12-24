package rabbitmq

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/kirmala/code_runner/consumer/internal/domain"
	"github.com/kirmala/code_runner/contracts/gen/pb"
	"github.com/streadway/amqp"
	"google.golang.org/protobuf/proto"
)

type taskServiceMock struct {
	calls    int
	received []domain.Task
	err      error
}

func (m *taskServiceMock) Process(_ context.Context, task domain.Task) error {
	m.calls++
	m.received = append(m.received, task)
	return m.err
}

const validTaskID = "6f1c2a7e-3b4d-4c5e-9f60-718293a4b5c6"

func newReceiver(svc *taskServiceMock) *TaskReceiver {
	return &TaskReceiver{taskService: svc}
}

func delivery(t *testing.T, msg *pb.TaskExecutionMessage) amqp.Delivery {
	t.Helper()
	body, err := proto.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal test message: %v", err)
	}
	return amqp.Delivery{Body: body}
}

func assertNotProcessed(t *testing.T, svc *taskServiceMock, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if svc.calls != 0 {
		t.Fatalf("service must not be called on invalid message, called %d times", svc.calls)
	}
}

func assertProcessedOnce(t *testing.T, svc *taskServiceMock, err error) domain.Task {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if svc.calls != 1 {
		t.Fatalf("expected service to be called once, called %d times", svc.calls)
	}
	return svc.received[0]
}

func TestTaskHandler_ValidPythonMessage_PassesMappedTaskToService(t *testing.T) {
	svc := &taskServiceMock{}
	d := delivery(t, &pb.TaskExecutionMessage{
		TaskId:     validTaskID,
		Code:       "print(2 + 2)",
		Translator: pb.TaskTranslator_TASK_TRANSLATOR_PYTHON,
	})

	err := newReceiver(svc).taskHandler(context.Background(), d)

	task := assertProcessedOnce(t, svc, err)
	if task.Id != uuid.MustParse(validTaskID) {
		t.Errorf("id: want %s, got %s", validTaskID, task.Id)
	}
	if task.Code != "print(2 + 2)" {
		t.Errorf("code: want %q, got %q", "print(2 + 2)", task.Code)
	}
	if task.Translator != domain.PythonTranslator {
		t.Errorf("translator: want %v, got %v", domain.PythonTranslator, task.Translator)
	}
}

func TestTaskHandler_EachSupportedTranslator_IsMappedToDomain(t *testing.T) {
	cases := []struct {
		name  string
		proto pb.TaskTranslator
		want  domain.Translator
	}{
		{"python", pb.TaskTranslator_TASK_TRANSLATOR_PYTHON, domain.PythonTranslator},
		{"clang", pb.TaskTranslator_TASK_TRANSLATOR_CLANG, domain.ClangTranslator},
		{"g++", pb.TaskTranslator_TASK_TRANSLATOR_GPP, domain.GppTranslator},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := &taskServiceMock{}
			d := delivery(t, &pb.TaskExecutionMessage{TaskId: validTaskID, Code: "x", Translator: tc.proto})

			err := newReceiver(svc).taskHandler(context.Background(), d)

			if got := assertProcessedOnce(t, svc, err).Translator; got != tc.want {
				t.Errorf("want %v, got %v", tc.want, got)
			}
		})
	}
}

func TestTaskHandler_UnknownTranslator_ReturnsErrorAndSkipsService(t *testing.T) {
	svc := &taskServiceMock{}
	d := delivery(t, &pb.TaskExecutionMessage{
		TaskId:     validTaskID,
		Code:       "x",
		Translator: pb.TaskTranslator_TASK_TRANSLATOR_UNKNOWN,
	})

	err := newReceiver(svc).taskHandler(context.Background(), d)

	assertNotProcessed(t, svc, err)
}

func TestTaskHandler_TranslatorOutOfEnumRange_ReturnsErrorAndSkipsService(t *testing.T) {
	svc := &taskServiceMock{}
	d := delivery(t, &pb.TaskExecutionMessage{
		TaskId:     validTaskID,
		Code:       "x",
		Translator: pb.TaskTranslator_TASK_TRANSLATOR_GPP + 1,
	})

	err := newReceiver(svc).taskHandler(context.Background(), d)

	assertNotProcessed(t, svc, err)
}

func TestTaskHandler_MalformedTaskId_ReturnsErrorAndSkipsService(t *testing.T) {
	svc := &taskServiceMock{}
	d := delivery(t, &pb.TaskExecutionMessage{
		TaskId:     "not-a-uuid",
		Code:       "x",
		Translator: pb.TaskTranslator_TASK_TRANSLATOR_PYTHON,
	})

	err := newReceiver(svc).taskHandler(context.Background(), d)

	assertNotProcessed(t, svc, err)
}

func TestTaskHandler_EmptyTaskId_ReturnsErrorAndSkipsService(t *testing.T) {
	svc := &taskServiceMock{}
	d := delivery(t, &pb.TaskExecutionMessage{
		TaskId:     "",
		Code:       "x",
		Translator: pb.TaskTranslator_TASK_TRANSLATOR_PYTHON,
	})

	err := newReceiver(svc).taskHandler(context.Background(), d)

	assertNotProcessed(t, svc, err)
}

func TestTaskHandler_NilUUID_IsAccepted(t *testing.T) {
	svc := &taskServiceMock{}
	d := delivery(t, &pb.TaskExecutionMessage{
		TaskId:     uuid.Nil.String(),
		Code:       "x",
		Translator: pb.TaskTranslator_TASK_TRANSLATOR_PYTHON,
	})

	err := newReceiver(svc).taskHandler(context.Background(), d)

	if got := assertProcessedOnce(t, svc, err).Id; got != uuid.Nil {
		t.Errorf("want nil uuid, got %s", got)
	}
}

func TestTaskHandler_CorruptedBody_ReturnsErrorAndSkipsService(t *testing.T) {
	svc := &taskServiceMock{}
	d := amqp.Delivery{Body: []byte{0xff, 0xff, 0xff}}

	err := newReceiver(svc).taskHandler(context.Background(), d)

	assertNotProcessed(t, svc, err)
}

func TestTaskHandler_EmptyBody_ReturnsErrorAndSkipsService(t *testing.T) {
	svc := &taskServiceMock{}
	d := amqp.Delivery{Body: nil}

	err := newReceiver(svc).taskHandler(context.Background(), d)

	assertNotProcessed(t, svc, err)
}

func TestTaskHandler_EmptyCode_IsPassedToService(t *testing.T) {
	svc := &taskServiceMock{}
	d := delivery(t, &pb.TaskExecutionMessage{
		TaskId:     validTaskID,
		Code:       "",
		Translator: pb.TaskTranslator_TASK_TRANSLATOR_PYTHON,
	})

	err := newReceiver(svc).taskHandler(context.Background(), d)

	if got := assertProcessedOnce(t, svc, err).Code; got != "" {
		t.Errorf("want empty code, got %q", got)
	}
}

func TestTaskHandler_LargeCodeWithSpecialChars_IsPassedUnchanged(t *testing.T) {
	code := strings.Repeat("print('привет \"мир\"')\n\t", 50_000)
	svc := &taskServiceMock{}
	d := delivery(t, &pb.TaskExecutionMessage{
		TaskId:     validTaskID,
		Code:       code,
		Translator: pb.TaskTranslator_TASK_TRANSLATOR_PYTHON,
	})

	err := newReceiver(svc).taskHandler(context.Background(), d)

	if got := assertProcessedOnce(t, svc, err).Code; got != code {
		t.Errorf("code changed in transit: len want %d, got %d", len(code), len(got))
	}
}

func TestTaskHandler_BuiltTask_HasEmptyStatusAndResult(t *testing.T) {
	svc := &taskServiceMock{}
	d := delivery(t, &pb.TaskExecutionMessage{
		TaskId:     validTaskID,
		Code:       "x",
		Translator: pb.TaskTranslator_TASK_TRANSLATOR_PYTHON,
	})

	err := newReceiver(svc).taskHandler(context.Background(), d)

	task := assertProcessedOnce(t, svc, err)
	if task.Status != domain.UnknownStatus || task.Result != "" {
		t.Errorf("want empty status and result, got status=%v result=%q", task.Status, task.Result)
	}
}

func TestTaskHandler_ServiceError_IsReturned(t *testing.T) {
	wantErr := errors.New("runner unavailable")
	svc := &taskServiceMock{err: wantErr}
	d := delivery(t, &pb.TaskExecutionMessage{
		TaskId:     validTaskID,
		Code:       "x",
		Translator: pb.TaskTranslator_TASK_TRANSLATOR_PYTHON,
	})

	err := newReceiver(svc).taskHandler(context.Background(), d)

	if !errors.Is(err, wantErr) {
		t.Fatalf("want %v, got %v", wantErr, err)
	}
	if svc.calls != 1 {
		t.Fatalf("expected service to be called once, called %d times", svc.calls)
	}
}
