package shared

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBulkApply(t *testing.T) {
	tests := []struct {
		name         string
		items        []int
		op           func(int) error
		stopOnError  bool
		wantAffected int
		wantErrCount int
	}{
		{
			name:  "all succeed",
			items: []int{1, 2, 3, 4, 5},
			op: func(i int) error {
				return nil
			},
			stopOnError:  false,
			wantAffected: 5,
			wantErrCount: 0,
		},
		{
			name:  "some fail, continue on error",
			items: []int{1, 2, 3, 4, 5},
			op: func(i int) error {
				if i == 2 || i == 4 {
					return errors.New("error")
				}
				return nil
			},
			stopOnError:  false,
			wantAffected: 3,
			wantErrCount: 2,
		},
		{
			name:  "stop on first error",
			items: []int{1, 2, 3, 4, 5},
			op: func(i int) error {
				if i == 3 {
					return errors.New("error")
				}
				return nil
			},
			stopOnError:  true,
			wantAffected: 2,
			wantErrCount: 1,
		},
		{
			name:  "first item fails, stop immediately",
			items: []int{1, 2, 3},
			op: func(i int) error {
				return errors.New("always fails")
			},
			stopOnError:  true,
			wantAffected: 0,
			wantErrCount: 1,
		},
		{
			name:  "last item fails",
			items: []int{1, 2, 3},
			op: func(i int) error {
				if i == 3 {
					return errors.New("last fails")
				}
				return nil
			},
			stopOnError:  true,
			wantAffected: 2,
			wantErrCount: 1,
		},
		{
			name:  "empty slice",
			items: []int{},
			op: func(i int) error {
				return nil
			},
			stopOnError:  false,
			wantAffected: 0,
			wantErrCount: 0,
		},
		{
			name:  "single item success",
			items: []int{42},
			op: func(i int) error {
				return nil
			},
			stopOnError:  false,
			wantAffected: 1,
			wantErrCount: 0,
		},
		{
			name:  "single item failure",
			items: []int{42},
			op: func(i int) error {
				return errors.New("single error")
			},
			stopOnError:  false,
			wantAffected: 0,
			wantErrCount: 1,
		},
		{
			name:  "all fail, continue",
			items: []int{1, 2, 3},
			op: func(i int) error {
				return errors.New("all fail")
			},
			stopOnError:  false,
			wantAffected: 0,
			wantErrCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			affected, errs := BulkApply(tt.items, tt.op, tt.stopOnError)
			assert.Equal(t, tt.wantAffected, affected)
			assert.Len(t, errs, tt.wantErrCount)
		})
	}
}

func TestParseIDList(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "comma separated IDs",
			input: "1,2,3,4,5",
			want:  []string{"1", "2", "3", "4", "5"},
		},
		{
			name:  "names with comma",
			input: "bug,enhancement,feature-request",
			want:  []string{"bug", "enhancement", "feature-request"},
		},
		{
			name:  "with whitespace",
			input: "1, 2, 3 , 4 ,5",
			want:  []string{"1", "2", "3", "4", "5"},
		},
		{
			name:  "single ID",
			input: "123",
			want:  []string{"123"},
		},
		{
			name:  "empty string",
			input: "",
			want:  nil,
		},
		{
			name:  "whitespace only",
			input: "   ,  ,  ",
			want:  []string{},
		},
		{
			name:  "empty entries filtered out",
			input: "1,,2,",
			want:  []string{"1", "2"},
		},
		{
			name:  "mixed IDs and names",
			input: "bug,5,enhancement,10",
			want:  []string{"bug", "5", "enhancement", "10"},
		},
		{
			name:  "single empty entry",
			input: ",",
			want:  []string{},
		},
		{
			name:  "trailing comma",
			input: "1,2,3,",
			want:  []string{"1", "2", "3"},
		},
		{
			name:  "leading comma",
			input: ",1,2,3",
			want:  []string{"1", "2", "3"},
		},
		{
			name:  "names with hyphens",
			input: "good-first-issue,needs-triage,ready-to-merge",
			want:  []string{"good-first-issue", "needs-triage", "ready-to-merge"},
		},
		{
			name:  "numeric strings",
			input: "100,200,300",
			want:  []string{"100", "200", "300"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseIDList(tt.input)
			assert.Equal(t, tt.want, got)
		})
	}
}
