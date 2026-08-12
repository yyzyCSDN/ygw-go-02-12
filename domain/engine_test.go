package domain

import (
	"encoding/json"
	"testing"
)

func TestWorkflowBoardLifecycle(t *testing.T) {
	engine := NewWorkflowBoard()
	if err := engine.OpenReview(); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterTicket(WorkflowBoardRecord{ID: "primary", Quantity: 4, Labels: map[string]string{"zone": "a"}}); err != nil {
		t.Fatal(err)
	}
	if err := engine.SubmitTicket("primary", 3); err != nil {
		t.Fatal(err)
	}
	if err := engine.ReturnTicket("primary", 2); err != nil {
		t.Fatal(err)
	}
	if got := engine.CountPending(); got != 5 {
		t.Fatalf("count = %d; want 5", got)
	}
	if err := engine.CloseReview(); err != nil {
		t.Fatal(err)
	}
}

func TestWorkflowBoardPrioritiesAndExport(t *testing.T) {
	engine := NewWorkflowBoard()
	_ = engine.RegisterTicket(WorkflowBoardRecord{ID: "low", Quantity: 1})
	_ = engine.RegisterTicket(WorkflowBoardRecord{ID: "high", Quantity: 2})
	if err := engine.EscalateTicket("high", 9); err != nil {
		t.Fatal(err)
	}
	values := engine.List()
	if len(values) != 2 || values[0].ID != "high" {
		t.Fatalf("unexpected order: %#v", values)
	}
	values[0].Labels = map[string]string{"changed": "yes"}
	data, err := engine.ExportWorkflow()
	if err != nil || !json.Valid(data) {
		t.Fatalf("invalid export: %s, %v", data, err)
	}
}

func TestWorkflowBoardRejectsInvalidOperations(t *testing.T) {
	engine := NewWorkflowBoard()
	if err := engine.RegisterTicket(WorkflowBoardRecord{}); err == nil {
		t.Fatal("expected blank id error")
	}
	if err := engine.RegisterTicket(WorkflowBoardRecord{ID: "one", Quantity: 1}); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterTicket(WorkflowBoardRecord{ID: "one"}); err == nil {
		t.Fatal("expected duplicate error")
	}
	if err := engine.ReturnTicket("one", 2); err == nil {
		t.Fatal("expected insufficient quantity error")
	}
	if err := engine.EscalateTicket("missing", 1); err == nil {
		t.Fatal("expected missing record error")
	}
}
