// Package types defines the types the gradual checker reasons about.
//
// # Generics
//
// Parametric polymorphism is carried by the types themselves, and erased
// before a back end sees it:
//
//   - A TypeVar is a type parameter (`T` in `fn id[T](x T) T`). It has an
//     identity (ID, allocated once per declaration) and an optional
//     constraint, "comparable" or "ordered". Inside the declaration it is
//     opaque: equal only to itself.
//   - A generic function is a FuncType with TypeParams set. A call
//     instantiates it: Bind unifies each parameter type with the type of the
//     argument, left to right, filling a map from TypeVar ID to type, and
//     Instantiate applies that map to the result. A variable left unbound
//     becomes AnyType: inference never fails, it falls back to gradual.
//   - A generic named type keeps its declaration's Params on KittyType and
//     SumType, and an instantiation (`Option[int]`) is the same type with Args.
//     Equality is nominal on the name and gradual on the arguments, so
//     `Option[int]` fits `Option[any]` and the bare `Option`, which has none.
//     A generic alias is expanded where it is used, so AliasType never holds
//     arguments.
//   - ListType and MapType already carry their element type; an annotation
//     `list[int]` now fills it in.
//
// Erase turns every TypeVar into AnyType. The checker hands that form to the
// back ends, which see a generic function as one whose parameters and result
// are of no known type, and so generate it boxed.
package types
