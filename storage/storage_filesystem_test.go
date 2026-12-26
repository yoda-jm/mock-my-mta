package storage

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// test that we can create a new storage layer
func TestCreateStorage(t *testing.T) {
	// new temporary test folder
	testCases := []struct {
		storageType string
		isError     bool
	}{
		{"eml", false},
		{"mailhog", false},
		{"invalid", true},
	}
	for _, data := range testCases {
		t.Run(data.storageType, func(t *testing.T) {
			tmpFolder := t.TempDir()
			storage, err := newFilesystemStorage(tmpFolder, data.storageType)
			// check if we got the expected error
			if data.isError && err == nil {
				t.Errorf("expected error, got nil (storage type %s)", data.storageType)
			}
			if !data.isError && err != nil {
				t.Errorf("expected no error, got %v (storage type %s)", err, data.storageType)
			}
			// check that storage is not nil when there is no error
			if !data.isError && storage == nil {
				t.Errorf("expected storage, got nil (storage type %s)", data.storageType)
			}
		})
	}
}

func TestLoadCreatesFolder(t *testing.T) {
	tmpFolder := t.TempDir()
	storageFolder := filepath.Join(tmpFolder, "eml")
	storage, err := newFilesystemStorage(storageFolder, "eml")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	// load the storage
	err = storage.load(nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	// check that storageFolder exists and is a folder
	if stat, err := os.Stat(storageFolder); err != nil || !stat.IsDir() {
		t.Errorf("expected folder to be created, got %v", err)
	}
}

var simpleEmail = `From: from@example.com
To: to1@example.com
Subject: Test email

This is the body of the email.`

func TestEMLStorage(t *testing.T) {
	tmpFolder := t.TempDir()
	storageFolder := filepath.Join(tmpFolder, "eml")
	storage, err := newFilesystemStorage(storageFolder, "eml")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	// load the storage
	err = storage.load(nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	// set the email using raw bytes
	const emailID = "simple-email"
	err = storage.setWithID(emailID, []byte(simpleEmail))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	// check that the email file exists
	emailFile := filepath.Join(storageFolder, emailID+".eml")
	if _, err := os.Stat(emailFile); err != nil {
		t.Errorf("expected email file to exist, got %v", err)
	}
	// check that the ID is in the list
	ids, err := storage.getAllEmailIDs()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(ids) != 1 || ids[0] != emailID {
		t.Errorf("expected email ID in list, got %v", ids)
	}
	// check that the retrieval of the email works and is the same
	retrievedMessage, err := storage.getRawBody(emailID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	// check that split/sort the email lines returns the same arrays
	// this is required because the mail parser is reordering the headers
	sortedLinesExpected := strings.Split(simpleEmail, "\n")
	sort.Strings(sortedLinesExpected)
	sortedLinesRetrieved := strings.Split(string(retrievedMessage), "\n")
	sort.Strings(sortedLinesRetrieved)
	if len(sortedLinesExpected) != len(sortedLinesRetrieved) {
		t.Errorf("expected same number of lines, got %d and %d", len(sortedLinesExpected), len(sortedLinesRetrieved))
	}
	for i, line := range sortedLinesExpected {
		if line != sortedLinesRetrieved[i] {
			t.Errorf("expected same line, got %s and %s", line, sortedLinesRetrieved[i])
		}
	}
}

func TestMailhogStorage(t *testing.T) {
	tmpFolder := t.TempDir()
	storageFolder := filepath.Join(tmpFolder, "mailhog")
	storage, err := newFilesystemStorage(storageFolder, "mailhog")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	// load the storage
	err = storage.load(nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	// set the email using raw bytes
	const emailID = "simple-email"
	err = storage.setWithID(emailID, []byte(simpleEmail))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	// check that the email file exists
	emailFile := filepath.Join(storageFolder, emailID+"@mailhog.example")
	if _, err := os.Stat(emailFile); err != nil {
		t.Errorf("expected email file to exist, got %v", err)
	}
	// check that the ID is in the list
	ids, err := storage.getAllEmailIDs()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(ids) != 1 || ids[0] != emailID {
		t.Errorf("expected email ID in list, got %v", ids)
	}
	// FIXME: check that the email content starts with a mailhog header
	// check that the retrieval of the email works and is the same
	retrievedMessage, err := storage.getRawBody(emailID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	// check that split/sort the email lines returns the same arrays
	// this is required because the mail parser is reordering the headers
	sortedLinesExpected := strings.Split(simpleEmail, "\n")
	sort.Strings(sortedLinesExpected)
	sortedLinesRetrieved := strings.Split(string(retrievedMessage), "\n")
	sort.Strings(sortedLinesRetrieved)
	if len(sortedLinesExpected) != len(sortedLinesRetrieved) {
		t.Errorf("expected same number of lines, got %d and %d", len(sortedLinesExpected), len(sortedLinesRetrieved))
	}
	for i, line := range sortedLinesExpected {
		if line != sortedLinesRetrieved[i] {
			t.Errorf("expected same line, got %s and %s", line, sortedLinesRetrieved[i])
		}
	}
}

func TestFilesystemStorage_RefusesIDsOutsideFolder(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "emails")
	if err := os.Mkdir(folder, 0755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(root, "outside.eml")
	if err := os.WriteFile(outside, []byte("From: a@example.com\r\n\r\nprivate\r\n"), 0644); err != nil {
		t.Fatal(err)
	}
	storage, err := newFilesystemStorage(folder, "eml")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", "../outside", `..\outside`, filepath.Join(root, "outside")} {
		if err := storage.DeleteEmailByID(id); err == nil {
			t.Errorf("DeleteEmailByID(%q) should fail", id)
		}
		if _, err := storage.GetRawEmail(id); err == nil {
			t.Errorf("GetRawEmail(%q) should fail", id)
		}
		if _, err := storage.GetEmailByID(id); err == nil {
			t.Errorf("GetEmailByID(%q) should fail", id)
		}
		if err := storage.setWithID(id, []byte("From: a@example.com\r\n\r\nx\r\n")); err == nil {
			t.Errorf("setWithID(%q) should fail", id)
		}
	}
	if _, err := os.Stat(outside); err != nil {
		t.Errorf("the file outside the folder should still be there: %v", err)
	}
}
