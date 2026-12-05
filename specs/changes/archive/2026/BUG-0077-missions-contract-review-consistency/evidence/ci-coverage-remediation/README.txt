CI coverage remediation evidence (2026-12-05)

Cause: the earlier coverage evidence used Go 1.27.0. That toolchain is affected by golang/go#80974, which duplicates statement counts in split coverage blocks and inflated the archived 90% result. CI correctly failed at 89.10% (4072/4570) under the corrected statement scope.

Correction: pin Go 1.27.4 in go.mod, enforce the pin in tools/test-workflow-contract.sh, and add focused public-boundary tests for dispute listing/error mapping and approval/lifecycle error mapping. No production service behavior changed.

Files:
- toolchain-contract-red.txt: static contract failed before the Go pin.
- toolchain-contract-green.txt: static contract passes after the Go pin.
- focused-boundary-tests.log: focused HTTP boundary characterization tests pass.
- coverage-probe.txt: focused tests add 47 covered statements; block-wise estimate 90.13%.
- validator.log / validator-summary.txt: full validator evidence for the completed PASS run.
- independent-reviews.txt: final independent security and PR review outcomes.
