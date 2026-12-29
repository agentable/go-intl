# Node v26.15.0 observations with ICU 78.3 / CLDR 48.0 and ICU 79.1 / CLDR 49.0

id: locale-node-v26-norwegian-sign
source: node:v26.15.0:locale:canonicalization
owner: locale
status: accepted
adopted_fixture: locale-manual-norwegian-sign
reason: The bundled CLDR 48.1 language alias for sgn-NO is nsi. Node returns nsl.
review_after: 2027-06-30
removal_path: Compare the generated language alias and Node result on the next data update. Resolve when they agree.

id: locale-node-v26-central-time-alias
source: node:v26.15.0:locale:canonicalization
owner: locale
status: accepted
adopted_fixture: locale-manual-central-time-alias
reason: CLDR 48.1 lists uschi as the preferred Unicode tz type for cst6cdt. Node keeps cst6cdt.
review_after: 2027-06-30
removal_path: Replay en-u-tz-cst6cdt after the next Node or CLDR update. Resolve when the canonical tags agree.

id: locale-node-v26-maximize-guoyu
source: node:v26.15.0:locale:canonicalization
owner: locale
status: accepted
adopted_fixture: locale-manual-maximize-guoyu
reason: ECMA-402 maximize constructs a locale from the expanded tag, activating the zh-guoyu alias. Node keeps guoyu until its result is parsed again.
review_after: 2027-06-30
removal_path: Replay after the next Node update. Resolve when the maximized tag already has its canonical spelling.

id: locale-node-v26-transformed-key
source: node:v26.15.0:locale:canonicalization
owner: locale
status: accepted
adopted_fixture: locale-manual-transformed-key
reason: Go keeps the first transformed value. Node sorts both fields, which changes the first value.
review_after: 2027-06-30
removal_path: Replay en-t-m0-ungegn-m0-alaloc after a Node or CLDR update. Resolve when the canonical tags agree.

id: locale-node-v26-posix-variant
source: node:v26.15.0:locale:canonicalization
owner: locale
status: accepted
adopted_fixture: locale-manual-posix-variant
reason: Go keeps the POSIX variant in the base name so that Variants can replace it. Node moves it to a Unicode extension.
review_after: 2027-06-30
removal_path: Replay en-US-posix after a Node or CLDR update. Resolve when the canonical tags agree.

id: locale-node-v26-keyed-yes
source: node:v26.15.0:locale:canonicalization
owner: locale
status: accepted
adopted_fixture: locale-manual-keyed-yes
reason: Go applies the yes alias to kn and preserves the unknown values of co and nu. Node drops yes from all three keys.
review_after: 2027-06-30
removal_path: Replay en-u-ca-islamicc-co-yes-kn-yes-nu-yes after a Node or CLDR update. Resolve when the canonical tags agree.
