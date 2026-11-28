package core

import (
	"context"
	"strings"
	"testing"

	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
)

func TestEngineLifecycleFilesPlanfenceBranchAudit(t *testing.T) {
	eng, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()

	ctx := context.Background()
	folder, err := eng.CreateFolder("", "Product Strategy", "Specs and pricing", agentdropv1.FolderStorage_FOLDER_STORAGE_OFFLINE, "cli_1")
	if err != nil {
		t.Fatalf("CreateFolder: %v", err)
	}

	// Commit source file
	srcFile, err := eng.CommitFileBytes(ctx, "", folder.Id, "pricing.csv", []byte("tier,price\npro,20\n"), eng.UserID(), "human", "initial pricing", "", "", nil)
	if err != nil {
		t.Fatalf("CommitFileBytes src: %v", err)
	}

	// Commit derived output with Planfence dependency on srcFile v1
	outFile, err := eng.CommitFileBytes(ctx, "", folder.Id, "summary.md", []byte("# Pricing Summary\nPro is $20.\n"), eng.UserID(), "human", "initial summary", "", "", []SourceRef{
		{FileID: srcFile.Id, VersionID: srcFile.Versions[0].Id, How: "declared"},
	})
	if err != nil {
		t.Fatalf("CommitFileBytes out: %v", err)
	}

	// Update source file -> outFile should become NeedsReview (Planfence)
	if _, err := eng.CommitFileBytes(ctx, "", folder.Id, "pricing.csv", []byte("tier,price\npro,25\n"), eng.UserID(), "human", "bumped price", "", "", nil); err != nil {
		t.Fatalf("CommitFileBytes src v2: %v", err)
	}
	updatedOut, err := eng.GetFile("", outFile.Id)
	if err != nil {
		t.Fatalf("GetFile: %v", err)
	}
	if updatedOut.Status != agentdropv1.FileStatus_FILE_STATUS_NEEDS_REVIEW {
		t.Fatalf("expected Planfence NEEDS_REVIEW, got %v", updatedOut.Status)
	}

	// Secret scanner should block AWS key
	_, err = eng.CommitFileBytes(ctx, "", folder.Id, "secrets.env", []byte("AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE\n"), eng.UserID(), "human", "oops", "", "", nil)
	if err == nil || !strings.Contains(err.Error(), "Secret scanner blocked") {
		t.Fatalf("expected secret scanner block, got %v", err)
	}

	// Verify audit hash chain
	valid, checked, detail, err := eng.VerifyAudit("")
	if err != nil || !valid || checked < 3 {
		t.Fatalf("VerifyAudit failed: valid=%v checked=%d detail=%s err=%v", valid, checked, detail, err)
	}

	// Snapshot should include folder, files, audit
	snap, err := eng.GetSnapshot("")
	if err != nil {
		t.Fatalf("GetSnapshot: %v", err)
	}
	if len(snap.Folders) == 0 || len(snap.Files) < 2 {
		t.Fatalf("unexpected snapshot counts: folders=%d files=%d", len(snap.Folders), len(snap.Files))
	}
}
