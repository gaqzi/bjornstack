//bs:edge // want `^//bs:edge goes on a package: put it in that doc comment, with no blank line before the declaration \(roles\)$`

//bs:projector // want `^//bs:projector goes on a package: put it in that doc comment, with no blank line before the declaration \(roles\)$`

//bs:domain // want `^//bs:domain goes on a package: put it in that doc comment, with no blank line before the declaration \(roles\)$`

package roles

//bs:recover // want `^//bs:recover goes on a function or method: put it in that doc comment, with no blank line before the declaration \(roles\)$`

func DetachedRecover() {}
