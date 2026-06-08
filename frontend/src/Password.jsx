import { zxcvbn, zxcvbnOptions } from '@zxcvbn-ts/core'
import * as zxcvbnCommonPackage from '@zxcvbn-ts/language-common'
import * as zxcvbnEnPackage from '@zxcvbn-ts/language-en'

// const password = 'somePassword'
// const options = {
//   translations: zxcvbnEnPackage.translations,
//   graphs: zxcvbnCommonPackage.adjacencyGraphs,
//   dictionary: {
//     ...zxcvbnCommonPackage.dictionary,
//     ...zxcvbnEnPackage.dictionary,
//   },
// }

// zxcvbnOptions.setOptions(options)

export function handleGenerate() {
  console.log('Generate clicked')
}

export function handleCheckPassword(password) {
  zxcvbnOptions.setOptions({})
  value = zxcvbn(password)
  console.log(value)
}
