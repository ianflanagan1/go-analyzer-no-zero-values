package nozerovalues_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/ianflanagan1/go-analyzer-no-zero-values/nozerovalues"
	"github.com/ianflanagan1/go-facts-proven-failures/provenfailures"
)

// Fixtures live under testdata/src at dotted import paths, such as
// example.com/violation, so that they don't count as the standard library's.
// The fixtures under example.com are the project's own; other.org/thirdparty
// stands for another module.

func run(t *testing.T, pkg string) {
	t.Helper()
	analysistest.Run(t, analysistest.TestData(), nozerovalues.NewAnalyzer(provenfailures.NewAnalyzer()), pkg)
}

func TestAnEmptyStructOrArrayLiteralOfAProjectTypeIsReportedButAnEmptySliceOrMapLiteralIsNot(t *testing.T) {
	run(t, "example.com/emptyliteral")
}

func TestALiteralZeroConvertedToAProjectTypeIsReportedButADeclaredConstantIsNot(t *testing.T) {
	run(t, "example.com/zeroconstant")
}

func TestNilUsedAsAProjectTypeIsReported(t *testing.T) {
	run(t, "example.com/nilvalue")
}

func TestALiteralThatLeavesOutAFieldOrElementHoldingAProjectTypeIsReported(t *testing.T) {
	run(t, "example.com/missingfield")
}

func TestAVariableDeclaredWithoutAValueIsReported(t *testing.T) {
	run(t, "example.com/vardecl")
}

func TestANilPointerToAProjectTypeIsReported(t *testing.T) {
	run(t, "example.com/nilpointer")
}

func TestNewOfAProjectTypeIsReported(t *testing.T) {
	run(t, "example.com/newcall")
}

func TestANamedResultOfAProjectTypeIsReported(t *testing.T) {
	run(t, "example.com/namedresult")
}

func TestMakingASliceWithZeroProjectElementsIsReported(t *testing.T) {
	run(t, "example.com/makeslice")
}

func TestAMapIndexReadWithoutCommaOkIsReported(t *testing.T) {
	run(t, "example.com/mapindex")
}

func TestAZeroValueReturnedBesideAFailureIsNotReported(t *testing.T) {
	run(t, "example.com/allowedreturn")
}

func TestAZeroValueReturnedWithoutAFailureBesideItIsReported(t *testing.T) {
	run(t, "example.com/successreturn")
}

func TestAStructTypeWithNoFieldsIsNotReported(t *testing.T) {
	run(t, "example.com/emptystruct")
}

func TestAZeroValueBesideAnErrorThatMayBeNilIsReported(t *testing.T) {
	run(t, "example.com/nilableerror")
}

func TestAZeroValueBesideAnErrorProvedNonNilIsNotReported(t *testing.T) {
	run(t, "example.com/nonnilerror")
}

func TestAZeroValueOfATypeParameterThatAProjectTypeMayInstantiateIsReported(t *testing.T) {
	run(t, "example.com/typeparam")
}

func TestBuiltInStandardLibraryAndThirdPartyTypesAreNotReported(t *testing.T) {
	run(t, "example.com/foreign")
}

func TestAZeroValueInATestFileIsReported(t *testing.T) {
	run(t, "example.com/testfiles")
}

// The standard library's packages here have no comment that analysistest
// would read as a want expectation, as runtime's and time's do.
func TestTheStandardLibrarysOwnCodeIsNotReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), nozerovalues.NewAnalyzer(provenfailures.NewAnalyzer()), "flag", "strconv")
}
