// Package ftfy repairs broken Unicode text, such as mojibake like "donâ€™t".
//
// FixText is the one-call entry point. FixTextWith takes a Config to choose
// which fixes run, FixAndExplain also returns the steps that were applied, and
// FixReader streams large inputs.
package ftfy
