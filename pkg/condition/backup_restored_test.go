package conditions

import (
	"testing"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestRestoreIsFailed(t *testing.T) {
	tests := []struct {
		name         string
		job          *batchv1.Job
		wantComplete bool
		wantFailed   bool
	}{
		{
			name:         "running",
			job:          &batchv1.Job{},
			wantComplete: false,
			wantFailed:   false,
		},
		{
			name: "complete",
			job: &batchv1.Job{
				Status: batchv1.JobStatus{
					Conditions: []batchv1.JobCondition{{Type: batchv1.JobComplete, Status: corev1.ConditionTrue}},
				},
			},
			wantComplete: true,
			wantFailed:   false,
		},
		{
			name: "failed",
			job: &batchv1.Job{
				Status: batchv1.JobStatus{
					Conditions: []batchv1.JobCondition{{Type: batchv1.JobFailed, Status: corev1.ConditionTrue}},
				},
			},
			wantComplete: true,
			wantFailed:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore := &mariadbv1alpha1.Restore{}
			SetCompleteWithJob(&restore.Status, tt.job)

			if got := restore.IsComplete(); got != tt.wantComplete {
				t.Errorf("IsComplete() = %v, want %v", got, tt.wantComplete)
			}
			if got := restore.IsFailed(); got != tt.wantFailed {
				t.Errorf("IsFailed() = %v, want %v", got, tt.wantFailed)
			}
		})
	}
}

func TestSetRestoreBackupFailed(t *testing.T) {
	mdb := &mariadbv1alpha1.MariaDB{}
	SetRestoringBackup(&mdb.Status)
	SetRestoreBackupFailed(&mdb.Status, "mariadb-restore")

	for _, conditionType := range []string{mariadbv1alpha1.ConditionTypeReady, mariadbv1alpha1.ConditionTypeBackupRestored} {
		c := meta.FindStatusCondition(mdb.Status.Conditions, conditionType)
		if c == nil {
			t.Fatalf("expected %s condition", conditionType)
		}
		if c.Status != metav1.ConditionFalse {
			t.Errorf("expected %s condition to be False, got %s", conditionType, c.Status)
		}
		if c.Reason != "RestoreBackupFailed" {
			t.Errorf("expected %s reason to be RestoreBackupFailed, got %s", conditionType, c.Reason)
		}
		if c.Message != "Restore 'mariadb-restore' failed" {
			t.Errorf("unexpected %s message: %s", conditionType, c.Message)
		}
	}
	// The MariaDB must stay in the restoring phase, so it is not reported as Ready nor
	// considered restored, and other operations keep waiting for the restore.
	if !mdb.IsRestoringBackup() {
		t.Error("expected MariaDB to still be restoring the backup")
	}
	if mdb.HasRestoredBackup() {
		t.Error("expected MariaDB to not have restored the backup")
	}
}
