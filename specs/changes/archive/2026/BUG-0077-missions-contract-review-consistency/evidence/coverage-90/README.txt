Coverage restoration evidence (2026-12-04)

workflow-contract-red.txt: RED after requiring the dormant integration-tagged suite in the CI contract; the workflow still omitted -tags=integration.
workflow-contract-green.txt: GREEN after CI used the tagged integration suite.
suite.log: full unit+integration suite with -tags=integration and project coverage profile enabled.
coverage-project.out: raw Go coverage profile used for block-wise OR measurement.
measurement.txt: exact project/domain/application/DynamoDB coverage measurement.
race-tags.log: race-enabled unit+integration suite with -tags=integration.
vacuous-scope-check.log: empty coverage profiles fail the validator gate rather than passing vacuously.
seed-integration.log: Python catalog integration test passes after the tagged Go suite ordering change.
final-validation-summary.txt: consolidated final exit-code and coverage summary after uncached race validation.
