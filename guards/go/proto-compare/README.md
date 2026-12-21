# proto-compare

Kind: analyzer
Status: works
Summary: protobuf messages are compared with `cmp.Diff(..., protocmp.Transform())`

A go/analysis analyzer that reports protobuf messages compared with
testify's equality assertions, and `cmp.Diff` or `cmp.Equal` called
without `protocmp.Transform()`. Catalog row `b-proto-compare`, build
order 28, in `guards/go/catalog.md`. Only modules that use
protobuf need it.

## Rule enforced

`languages/go.md`, rule **test-protobuf**, under "Tooling": compare
protobuf messages with `cmp.Diff(want, got, protocmp.Transform())`,
because `require.Equal` misreports on messages; nothing else uses
go-cmp.

## What it reports

- A call to `Equal`, `NotEqual`, `EqualValues` or `Exactly` (and their
  `f` forms) from testify `assert` or `require`, as a function or as an
  `*Assertions` method, when an argument is a `proto.Message` (has a
  `ProtoReflect` method) or a slice, array, map or pointer of one.
- A call to `cmp.Diff` or `cmp.Equal` with no `protocmp.Transform()`
  call among its options, whatever it compares, since the rule allows
  go-cmp only for protobuf.

## Protocol handoff

- **Rule ids:**
  - b-proto-compare: `languages/go.md` test-protobuf § Tooling.
- **Guard covers:**
  - b-proto-compare: testify `Equal`, `NotEqual`, `EqualValues` and
    `Exactly` on a protobuf message or a slice, array, map or pointer of
    one; `cmp.Diff` and `cmp.Equal` without `protocmp.Transform()`.
- **Protocol keeps:**
  - b-proto-compare: options spread from a variable (`opts...`); a
    message passed as `any` or inside a field of an ordinary struct.

<!-- generated:run -->
## Run

Catalog rows: [b-proto-compare](../catalog.md#b-implementable-ourselves)

```sh
$ go test ./analyzer/...
$ go build -o bin/proto-compare ./cmd/proto-compare
$ bin/proto-compare ./bad/...
$ bin/proto-compare ./good/...
$ go test ./bad/...
$ go test ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/proto-compare ./bad/...
./bad/event_test.go:25:2: require.Equal compares protobuf messages field by field, internal state included: use cmp.Diff(want, got, protocmp.Transform()) (test-protobuf)
./bad/event_test.go:33:13: cmp.Diff without protocmp.Transform(): go-cmp is used only for protobuf messages, with cmp.Diff(want, got, protocmp.Transform()) (test-protobuf)
(exit status 3)
```

```
$ go test ./bad/...
--- FAIL: TestStamp
    event_test.go:25: 
        	Error Trace:	./bad/event_test.go:25
        	Error:      	Not equal: 
        	            	expected: &timestamppb.Timestamp{state:impl.MessageState{NoUnkeyedLiterals:pragma.NoUnkeyedLiterals{}, DoNotCompare:pragma.DoNotCompare{}, DoNotCopy:pragma.DoNotCopy{}, atomicMessageInfo:(*impl.MessageInfo)(nil)}, Seconds:1773500966, Nanos:0, unknownFields:[]uint8(nil), sizeCache:0}
        	            	actual  : &timestamppb.Timestamp{state:impl.MessageState{NoUnkeyedLiterals:pragma.NoUnkeyedLiterals{}, DoNotCompare:pragma.DoNotCompare{}, DoNotCopy:pragma.DoNotCopy{}, atomicMessageInfo:(*impl.MessageInfo)(0xADDR)}, Seconds:1773500966, Nanos:0, unknownFields:[]uint8(nil), sizeCache:7}
        	            	
        	            	Diff:
        	            	--- Expected
        	            	+++ Actual
        	            	@@ -8,3 +8,1520 @@
        	            	   },
        	            	-  atomicMessageInfo: (*impl.MessageInfo)(<nil>)
        	            	+  atomicMessageInfo: (*impl.MessageInfo)({
        	            	+   GoReflectType: (*reflect.rtype)({
        	            	+    t: (abi.Type) {
        	            	+     Size_: (uintptr) 0x8,
        	            	+     PtrBytes: (uintptr) 0x8,
        	            	+     Hash: (uint32) 4066033664,
        	            	+     TFlag: (abi.TFlag) 41,
        	            	+     Align_: (uint8) 8,
        	            	+     FieldAlign_: (uint8) 8,
        	            	+     Kind_: (abi.Kind) 22,
        	            	+     Equal: (func(unsafe.Pointer, unsafe.Pointer) bool) 0xADDR,
        	            	+     GCData: (*uint8)(1),
        	            	+     Str: (abi.NameOff) 400943,
        	            	+     PtrToThis: (abi.TypeOff) 0
        	            	+    }
        	            	+   }),
        	            	+   Desc: (*filedesc.Message)({
        	            	+    Base: (filedesc.Base) {
        	            	+     L0: (filedesc.BaseL0) {
        	            	+      FullName: (protoreflect.FullName) (len=25) "google.protobuf.Timestamp",
        	            	+      ParentFile: (*filedesc.File)({
        	            	+       fileRaw: (filedesc.fileRaw) {
        	            	+        builder: (filedesc.Builder) {
        	            	+         GoPackagePath: (string) (len=50) "google.golang.org/protobuf/types/known/timestamppb",
        	            	+         RawDescriptor: ([]uint8) (len=255) {
        	            	+          00000000  0a 1f 67 6f 6f 67 6c 65  2f 70 72 6f 74 6f 62 75  |..google/protobu|
        	            	+          00000010  66 2f 74 69 6d 65 73 74  61 6d 70 2e 70 72 6f 74  |f/timestamp.prot|
        	            	+          00000020  6f 12 0f 67 6f 6f 67 6c  65 2e 70 72 6f 74 6f 62  |o..google.protob|
        	            	+          00000030  75 66 22 3b 0a 09 54 69  6d 65 73 74 61 6d 70 12  |uf";..Timestamp.|
        	            	+          00000040  18 0a 07 73 65 63 6f 6e  64 73 18 01 20 01 28 03  |...seconds.. .(.|
        	            	+          00000050  52 07 73 65 63 6f 6e 64  73 12 14 0a 05 6e 61 6e  |R.seconds....nan|
        	            	+          00000060  6f 73 18 02 20 01 28 05  52 05 6e 61 6e 6f 73 42  |os.. .(.R.nanosB|
        	            	+          00000070  85 01 0a 13 63 6f 6d 2e  67 6f 6f 67 6c 65 2e 70  |....com.google.p|
        	            	+          00000080  72 6f 74 6f 62 75 66 42  0e 54 69 6d 65 73 74 61  |rotobufB.Timesta|
        	            	+          00000090  6d 70 50 72 6f 74 6f 50  01 5a 32 67 6f 6f 67 6c  |mpProtoP.Z2googl|
        	            	+          000000a0  65 2e 67 6f 6c 61 6e 67  2e 6f 72 67 2f 70 72 6f  |e.golang.org/pro|
        	            	+          000000b0  74 6f 62 75 66 2f 74 79  70 65 73 2f 6b 6e 6f 77  |tobuf/types/know|
        	            	+          000000c0  6e 2f 74 69 6d 65 73 74  61 6d 70 70 62 f8 01 01  |n/timestamppb...|
        	            	+          000000d0  a2 02 03 47 50 42 aa 02  1e 47 6f 6f 67 6c 65 2e  |...GPB...Google.|
        	            	+          000000e0  50 72 6f 74 6f 62 75 66  2e 57 65 6c 6c 4b 6e 6f  |Protobuf.WellKno|
        	            	+          000000f0  77 6e 54 79 70 65 73 62  06 70 72 6f 74 6f 33     |wnTypesb.proto3|
        	            	+         },
        	            	+         NumEnums: (int32) 0,
        	            	+         NumMessages: (int32) 1,
        	            	+         NumExtensions: (int32) 0,
        	            	+         NumServices: (int32) 0,
        	            	+         TypeResolver: (*protoregistry.Types)({
        	            	+          typesByName: (protoregistry.typesByName) (len=1) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          extensionsByMessage: (protoregistry.extensionsByMessage) <nil>,
        	            	+          numEnums: (int) 0,
        	            	+          numMessages: (int) 1,
        	            	+          numExtensions: (int) 0
        	            	+         }),
        	            	+         FileRegistry: (*filetype.resolverByIndex)({
        	            	+          goTypes: ([]interface {}) (len=1) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          depIdxs: (filetype.depIdxs) (len=5) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          fileRegistry: (*protoregistry.Files)({
        	            	+           <max depth reached>
        	            	+          })
        	            	+         })
        	            	+        },
        	            	+        allEnums: ([]filedesc.Enum) {
        	            	+        },
        	            	+        allMessages: ([]filedesc.Message) (len=1) {
        	            	+         (filedesc.Message) {
        	            	+          Base: (filedesc.Base) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          L1: (filedesc.MessageL1) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          L2: (*filedesc.MessageL2)({
        	            	+           <max depth reached>
        	            	+          })
        	            	+         }
        	            	+        },
        	            	+        allExtensions: ([]filedesc.Extension) {
        	            	+        },
        	            	+        allServices: ([]filedesc.Service) {
        	            	+        }
        	            	+       },
        	            	+       L1: (filedesc.FileL1) {
        	            	+        Syntax: (protoreflect.Syntax) 3,
        	            	+        Edition: (filedesc.Edition) 999,
        	            	+        Path: (string) (len=31) "google/protobuf/timestamp.proto",
        	            	+        Package: (protoreflect.FullName) (len=15) "google.protobuf",
        	            	+        Enums: (filedesc.Enums) {
        	            	+         List: ([]filedesc.Enum) <nil>,
        	            	+         once: (sync.Once) {
        	            	+          _: (sync.noCopy) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          done: (atomic.Bool) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          m: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         byName: (map[protoreflect.Name]*filedesc.Enum) <nil>
        	            	+        },
        	            	+        Messages: (filedesc.Messages) {
        	            	+         List: ([]filedesc.Message) (len=1) {
        	            	+          (filedesc.Message) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         once: (sync.Once) {
        	            	+          _: (sync.noCopy) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          done: (atomic.Bool) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          m: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         byName: (map[protoreflect.Name]*filedesc.Message) <nil>
        	            	+        },
        	            	+        Extensions: (filedesc.Extensions) {
        	            	+         List: ([]filedesc.Extension) <nil>,
        	            	+         once: (sync.Once) {
        	            	+          _: (sync.noCopy) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          done: (atomic.Bool) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          m: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         byName: (map[protoreflect.Name]*filedesc.Extension) <nil>
        	            	+        },
        	            	+        Services: (filedesc.Services) {
        	            	+         List: ([]filedesc.Service) <nil>,
        	            	+         once: (sync.Once) {
        	            	+          _: (sync.noCopy) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          done: (atomic.Bool) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          m: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         byName: (map[protoreflect.Name]*filedesc.Service) <nil>
        	            	+        },
        	            	+        EditionFeatures: (filedesc.EditionFeatures) {
        	            	+         StripEnumPrefix: (int) 1,
        	            	+         IsFieldPresence: (bool) false,
        	            	+         IsLegacyRequired: (bool) false,
        	            	+         IsOpenEnum: (bool) true,
        	            	+         IsPacked: (bool) true,
        	            	+         IsUTF8Validated: (bool) true,
        	            	+         IsDelimitedEncoded: (bool) false,
        	            	+         IsJSONCompliant: (bool) true,
        	            	+         GenerateLegacyUnmarshalJSON: (bool) false,
        	            	+         APILevel: (int) 0
        	            	+        }
        	            	+       },
        	            	+       once: (uint32) 1,
        	            	+       mu: (sync.Mutex) {
        	            	+        _: (sync.noCopy) {
        	            	+        },
        	            	+        mu: (sync.Mutex) {
        	            	+         state: (int32) 0,
        	            	+         sema: (uint32) 0
        	            	+        }
        	            	+       },
        	            	+       L2: (*filedesc.FileL2)({
        	            	+        Options: (func() protoreflect.ProtoMessage) 0xADDR,
        	            	+        Imports: (filedesc.FileImports) <nil>,
        	            	+        OptionImports: (func() protoreflect.FileImports) <nil>,
        	            	+        Locations: (filedesc.SourceLocations) {
        	            	+         List: ([]protoreflect.SourceLocation) <nil>,
        	            	+         File: (protoreflect.FileDescriptor) <nil>,
        	            	+         once: (sync.Once) {
        	            	+          _: (sync.noCopy) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          done: (atomic.Bool) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          m: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         byPath: (map[filedesc.pathKey]int) <nil>
        	            	+        }
        	            	+       })
        	            	+      }),
        	            	+      Parent: (*filedesc.File)({
        	            	+       fileRaw: (filedesc.fileRaw) {
        	            	+        builder: (filedesc.Builder) {
        	            	+         GoPackagePath: (string) (len=50) "google.golang.org/protobuf/types/known/timestamppb",
        	            	+         RawDescriptor: ([]uint8) (len=255) {
        	            	+          00000000  0a 1f 67 6f 6f 67 6c 65  2f 70 72 6f 74 6f 62 75  |..google/protobu|
        	            	+          00000010  66 2f 74 69 6d 65 73 74  61 6d 70 2e 70 72 6f 74  |f/timestamp.prot|
        	            	+          00000020  6f 12 0f 67 6f 6f 67 6c  65 2e 70 72 6f 74 6f 62  |o..google.protob|
        	            	+          00000030  75 66 22 3b 0a 09 54 69  6d 65 73 74 61 6d 70 12  |uf";..Timestamp.|
        	            	+          00000040  18 0a 07 73 65 63 6f 6e  64 73 18 01 20 01 28 03  |...seconds.. .(.|
        	            	+          00000050  52 07 73 65 63 6f 6e 64  73 12 14 0a 05 6e 61 6e  |R.seconds....nan|
        	            	+          00000060  6f 73 18 02 20 01 28 05  52 05 6e 61 6e 6f 73 42  |os.. .(.R.nanosB|
        	            	+          00000070  85 01 0a 13 63 6f 6d 2e  67 6f 6f 67 6c 65 2e 70  |....com.google.p|
        	            	+          00000080  72 6f 74 6f 62 75 66 42  0e 54 69 6d 65 73 74 61  |rotobufB.Timesta|
        	            	+          00000090  6d 70 50 72 6f 74 6f 50  01 5a 32 67 6f 6f 67 6c  |mpProtoP.Z2googl|
        	            	+          000000a0  65 2e 67 6f 6c 61 6e 67  2e 6f 72 67 2f 70 72 6f  |e.golang.org/pro|
        	            	+          000000b0  74 6f 62 75 66 2f 74 79  70 65 73 2f 6b 6e 6f 77  |tobuf/types/know|
        	            	+          000000c0  6e 2f 74 69 6d 65 73 74  61 6d 70 70 62 f8 01 01  |n/timestamppb...|
        	            	+          000000d0  a2 02 03 47 50 42 aa 02  1e 47 6f 6f 67 6c 65 2e  |...GPB...Google.|
        	            	+          000000e0  50 72 6f 74 6f 62 75 66  2e 57 65 6c 6c 4b 6e 6f  |Protobuf.WellKno|
        	            	+          000000f0  77 6e 54 79 70 65 73 62  06 70 72 6f 74 6f 33     |wnTypesb.proto3|
        	            	+         },
        	            	+         NumEnums: (int32) 0,
        	            	+         NumMessages: (int32) 1,
        	            	+         NumExtensions: (int32) 0,
        	            	+         NumServices: (int32) 0,
        	            	+         TypeResolver: (*protoregistry.Types)({
        	            	+          typesByName: (protoregistry.typesByName) (len=1) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          extensionsByMessage: (protoregistry.extensionsByMessage) <nil>,
        	            	+          numEnums: (int) 0,
        	            	+          numMessages: (int) 1,
        	            	+          numExtensions: (int) 0
        	            	+         }),
        	            	+         FileRegistry: (*filetype.resolverByIndex)({
        	            	+          goTypes: ([]interface {}) (len=1) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          depIdxs: (filetype.depIdxs) (len=5) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          fileRegistry: (*protoregistry.Files)({
        	            	+           <max depth reached>
        	            	+          })
        	            	+         })
        	            	+        },
        	            	+        allEnums: ([]filedesc.Enum) {
        	            	+        },
        	            	+        allMessages: ([]filedesc.Message) (len=1) {
        	            	+         (filedesc.Message) {
        	            	+          Base: (filedesc.Base) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          L1: (filedesc.MessageL1) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          L2: (*filedesc.MessageL2)({
        	            	+           <max depth reached>
        	            	+          })
        	            	+         }
        	            	+        },
        	            	+        allExtensions: ([]filedesc.Extension) {
        	            	+        },
        	            	+        allServices: ([]filedesc.Service) {
        	            	+        }
        	            	+       },
        	            	+       L1: (filedesc.FileL1) {
        	            	+        Syntax: (protoreflect.Syntax) 3,
        	            	+        Edition: (filedesc.Edition) 999,
        	            	+        Path: (string) (len=31) "google/protobuf/timestamp.proto",
        	            	+        Package: (protoreflect.FullName) (len=15) "google.protobuf",
        	            	+        Enums: (filedesc.Enums) {
        	            	+         List: ([]filedesc.Enum) <nil>,
        	            	+         once: (sync.Once) {
        	            	+          _: (sync.noCopy) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          done: (atomic.Bool) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          m: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         byName: (map[protoreflect.Name]*filedesc.Enum) <nil>
        	            	+        },
        	            	+        Messages: (filedesc.Messages) {
        	            	+         List: ([]filedesc.Message) (len=1) {
        	            	+          (filedesc.Message) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         once: (sync.Once) {
        	            	+          _: (sync.noCopy) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          done: (atomic.Bool) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          m: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         byName: (map[protoreflect.Name]*filedesc.Message) <nil>
        	            	+        },
        	            	+        Extensions: (filedesc.Extensions) {
        	            	+         List: ([]filedesc.Extension) <nil>,
        	            	+         once: (sync.Once) {
        	            	+          _: (sync.noCopy) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          done: (atomic.Bool) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          m: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         byName: (map[protoreflect.Name]*filedesc.Extension) <nil>
        	            	+        },
        	            	+        Services: (filedesc.Services) {
        	            	+         List: ([]filedesc.Service) <nil>,
        	            	+         once: (sync.Once) {
        	            	+          _: (sync.noCopy) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          done: (atomic.Bool) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          m: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         byName: (map[protoreflect.Name]*filedesc.Service) <nil>
        	            	+        },
        	            	+        EditionFeatures: (filedesc.EditionFeatures) {
        	            	+         StripEnumPrefix: (int) 1,
        	            	+         IsFieldPresence: (bool) false,
        	            	+         IsLegacyRequired: (bool) false,
        	            	+         IsOpenEnum: (bool) true,
        	            	+         IsPacked: (bool) true,
        	            	+         IsUTF8Validated: (bool) true,
        	            	+         IsDelimitedEncoded: (bool) false,
        	            	+         IsJSONCompliant: (bool) true,
        	            	+         GenerateLegacyUnmarshalJSON: (bool) false,
        	            	+         APILevel: (int) 0
        	            	+        }
        	            	+       },
        	            	+       once: (uint32) 1,
        	            	+       mu: (sync.Mutex) {
        	            	+        _: (sync.noCopy) {
        	            	+        },
        	            	+        mu: (sync.Mutex) {
        	            	+         state: (int32) 0,
        	            	+         sema: (uint32) 0
        	            	+        }
        	            	+       },
        	            	+       L2: (*filedesc.FileL2)({
        	            	+        Options: (func() protoreflect.ProtoMessage) 0xADDR,
        	            	+        Imports: (filedesc.FileImports) <nil>,
        	            	+        OptionImports: (func() protoreflect.FileImports) <nil>,
        	            	+        Locations: (filedesc.SourceLocations) {
        	            	+         List: ([]protoreflect.SourceLocation) <nil>,
        	            	+         File: (protoreflect.FileDescriptor) <nil>,
        	            	+         once: (sync.Once) {
        	            	+          _: (sync.noCopy) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          done: (atomic.Bool) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          m: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         byPath: (map[filedesc.pathKey]int) <nil>
        	            	+        }
        	            	+       })
        	            	+      }),
        	            	+      Index: (int) 0
        	            	+     }
        	            	+    },
        	            	+    L1: (filedesc.MessageL1) {
        	            	+     Enums: (filedesc.Enums) {
        	            	+      List: ([]filedesc.Enum) <nil>,
        	            	+      once: (sync.Once) {
        	            	+       _: (sync.noCopy) {
        	            	+       },
        	            	+       done: (atomic.Bool) {
        	            	+        _: (atomic.noCopy) {
        	            	+        },
        	            	+        v: (uint32) 0
        	            	+       },
        	            	+       m: (sync.Mutex) {
        	            	+        _: (sync.noCopy) {
        	            	+        },
        	            	+        mu: (sync.Mutex) {
        	            	+         state: (int32) 0,
        	            	+         sema: (uint32) 0
        	            	+        }
        	            	+       }
        	            	+      },
        	            	+      byName: (map[protoreflect.Name]*filedesc.Enum) <nil>
        	            	+     },
        	            	+     Messages: (filedesc.Messages) {
        	            	+      List: ([]filedesc.Message) <nil>,
        	            	+      once: (sync.Once) {
        	            	+       _: (sync.noCopy) {
        	            	+       },
        	            	+       done: (atomic.Bool) {
        	            	+        _: (atomic.noCopy) {
        	            	+        },
        	            	+        v: (uint32) 0
        	            	+       },
        	            	+       m: (sync.Mutex) {
        	            	+        _: (sync.noCopy) {
        	            	+        },
        	            	+        mu: (sync.Mutex) {
        	            	+         state: (int32) 0,
        	            	+         sema: (uint32) 0
        	            	+        }
        	            	+       }
        	            	+      },
        	            	+      byName: (map[protoreflect.Name]*filedesc.Message) <nil>
        	            	+     },
        	            	+     Extensions: (filedesc.Extensions) {
        	            	+      List: ([]filedesc.Extension) <nil>,
        	            	+      once: (sync.Once) {
        	            	+       _: (sync.noCopy) {
        	            	+       },
        	            	+       done: (atomic.Bool) {
        	            	+        _: (atomic.noCopy) {
        	            	+        },
        	            	+        v: (uint32) 0
        	            	+       },
        	            	+       m: (sync.Mutex) {
        	            	+        _: (sync.noCopy) {
        	            	+        },
        	            	+        mu: (sync.Mutex) {
        	            	+         state: (int32) 0,
        	            	+         sema: (uint32) 0
        	            	+        }
        	            	+       }
        	            	+      },
        	            	+      byName: (map[protoreflect.Name]*filedesc.Extension) <nil>
        	            	+     },
        	            	+     EditionFeatures: (filedesc.EditionFeatures) {
        	            	+      StripEnumPrefix: (int) 1,
        	            	+      IsFieldPresence: (bool) false,
        	            	+      IsLegacyRequired: (bool) false,
        	            	+      IsOpenEnum: (bool) true,
        	            	+      IsPacked: (bool) true,
        	            	+      IsUTF8Validated: (bool) true,
        	            	+      IsDelimitedEncoded: (bool) false,
        	            	+      IsJSONCompliant: (bool) true,
        	            	+      GenerateLegacyUnmarshalJSON: (bool) false,
        	            	+      APILevel: (int) 0
        	            	+     },
        	            	+     Visibility: (int32) 0,
        	            	+     IsMapEntry: (bool) false,
        	            	+     IsMessageSet: (bool) false
        	            	+    },
        	            	+    L2: (*filedesc.MessageL2)({
        	            	+     Options: (func() protoreflect.ProtoMessage) <nil>,
        	            	+     Fields: (filedesc.Fields) {
        	            	+      List: ([]filedesc.Field) (len=2) {
        	            	+       (filedesc.Field) {
        	            	+        Base: (filedesc.Base) {
        	            	+         L0: (filedesc.BaseL0) {
        	            	+          FullName: (protoreflect.FullName) (len=33) "google.protobuf.Timestamp.seconds",
        	            	+          ParentFile: (*filedesc.File)({
        	            	+           <max depth reached>
        	            	+          }),
        	            	+          Parent: (*filedesc.Message)(<already shown>),
        	            	+          Index: (int) 0
        	            	+         }
        	            	+        },
        	            	+        L1: (filedesc.FieldL1) {
        	            	+         Options: (func() protoreflect.ProtoMessage) <nil>,
        	            	+         Number: (protowire.Number) 1,
        	            	+         Cardinality: (protoreflect.Cardinality) 1,
        	            	+         Kind: (protoreflect.Kind) 3,
        	            	+         StringName: (filedesc.stringName) {
        	            	+          hasJSON: (bool) true,
        	            	+          once: (sync.Once) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          nameJSON: (string) (len=7) "seconds",
        	            	+          nameText: (string) ""
        	            	+         },
        	            	+         IsProto3Optional: (bool) false,
        	            	+         IsLazy: (bool) false,
        	            	+         Default: (filedesc.defaultValue) {
        	            	+          has: (bool) false,
        	            	+          val: (protoreflect.Value) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          enum: (protoreflect.EnumValueDescriptor) <nil>,
        	            	+          bytes: ([]uint8) <nil>
        	            	+         },
        	            	+         ContainingOneof: (protoreflect.OneofDescriptor) <nil>,
        	            	+         Enum: (protoreflect.EnumDescriptor) <nil>,
        	            	+         Message: (protoreflect.MessageDescriptor) <nil>,
        	            	+         EditionFeatures: (filedesc.EditionFeatures) {
        	            	+          StripEnumPrefix: (int) 1,
        	            	+          IsFieldPresence: (bool) false,
        	            	+          IsLegacyRequired: (bool) false,
        	            	+          IsOpenEnum: (bool) true,
        	            	+          IsPacked: (bool) true,
        	            	+          IsUTF8Validated: (bool) true,
        	            	+          IsDelimitedEncoded: (bool) false,
        	            	+          IsJSONCompliant: (bool) true,
        	            	+          GenerateLegacyUnmarshalJSON: (bool) false,
        	            	+          APILevel: (int) 0
        	            	+         }
        	            	+        }
        	            	+       },
        	            	+       (filedesc.Field) {
        	            	+        Base: (filedesc.Base) {
        	            	+         L0: (filedesc.BaseL0) {
        	            	+          FullName: (protoreflect.FullName) (len=31) "google.protobuf.Timestamp.nanos",
        	            	+          ParentFile: (*filedesc.File)({
        	            	+           <max depth reached>
        	            	+          }),
        	            	+          Parent: (*filedesc.Message)(<already shown>),
        	            	+          Index: (int) 1
        	            	+         }
        	            	+        },
        	            	+        L1: (filedesc.FieldL1) {
        	            	+         Options: (func() protoreflect.ProtoMessage) <nil>,
        	            	+         Number: (protowire.Number) 2,
        	            	+         Cardinality: (protoreflect.Cardinality) 1,
        	            	+         Kind: (protoreflect.Kind) 5,
        	            	+         StringName: (filedesc.stringName) {
        	            	+          hasJSON: (bool) true,
        	            	+          once: (sync.Once) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          nameJSON: (string) (len=5) "nanos",
        	            	+          nameText: (string) ""
        	            	+         },
        	            	+         IsProto3Optional: (bool) false,
        	            	+         IsLazy: (bool) false,
        	            	+         Default: (filedesc.defaultValue) {
        	            	+          has: (bool) false,
        	            	+          val: (protoreflect.Value) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          enum: (protoreflect.EnumValueDescriptor) <nil>,
        	            	+          bytes: ([]uint8) <nil>
        	            	+         },
        	            	+         ContainingOneof: (protoreflect.OneofDescriptor) <nil>,
        	            	+         Enum: (protoreflect.EnumDescriptor) <nil>,
        	            	+         Message: (protoreflect.MessageDescriptor) <nil>,
        	            	+         EditionFeatures: (filedesc.EditionFeatures) {
        	            	+          StripEnumPrefix: (int) 1,
        	            	+          IsFieldPresence: (bool) false,
        	            	+          IsLegacyRequired: (bool) false,
        	            	+          IsOpenEnum: (bool) true,
        	            	+          IsPacked: (bool) true,
        	            	+          IsUTF8Validated: (bool) true,
        	            	+          IsDelimitedEncoded: (bool) false,
        	            	+          IsJSONCompliant: (bool) true,
        	            	+          GenerateLegacyUnmarshalJSON: (bool) false,
        	            	+          APILevel: (int) 0
        	            	+         }
        	            	+        }
        	            	+       }
        	            	+      },
        	            	+      once: (sync.Once) {
        	            	+       _: (sync.noCopy) {
        	            	+       },
        	            	+       done: (atomic.Bool) {
        	            	+        _: (atomic.noCopy) {
        	            	+        },
        	            	+        v: (uint32) 0
        	            	+       },
        	            	+       m: (sync.Mutex) {
        	            	+        _: (sync.noCopy) {
        	            	+        },
        	            	+        mu: (sync.Mutex) {
        	            	+         state: (int32) 0,
        	            	+         sema: (uint32) 0
        	            	+        }
        	            	+       }
        	            	+      },
        	            	+      byName: (map[protoreflect.Name]*filedesc.Field) <nil>,
        	            	+      byJSON: (map[string]*filedesc.Field) <nil>,
        	            	+      byText: (map[string]*filedesc.Field) <nil>,
        	            	+      byNum: (map[protowire.Number]*filedesc.Field) <nil>
        	            	+     },
        	            	+     Oneofs: (filedesc.Oneofs) {
        	            	+      List: ([]filedesc.Oneof) {
        	            	+      },
        	            	+      once: (sync.Once) {
        	            	+       _: (sync.noCopy) {
        	            	+       },
        	            	+       done: (atomic.Bool) {
        	            	+        _: (atomic.noCopy) {
        	            	+        },
        	            	+        v: (uint32) 0
        	            	+       },
        	            	+       m: (sync.Mutex) {
        	            	+        _: (sync.noCopy) {
        	            	+        },
        	            	+        mu: (sync.Mutex) {
        	            	+         state: (int32) 0,
        	            	+         sema: (uint32) 0
        	            	+        }
        	            	+       }
        	            	+      },
        	            	+      byName: (map[protoreflect.Name]*filedesc.Oneof) <nil>
        	            	+     },
        	            	+     ReservedNames: (filedesc.Names) {
        	            	+      List: ([]protoreflect.Name) <nil>,
        	            	+      once: (sync.Once) {
        	            	+       _: (sync.noCopy) {
        	            	+       },
        	            	+       done: (atomic.Bool) {
        	            	+        _: (atomic.noCopy) {
        	            	+        },
        	            	+        v: (uint32) 0
        	            	+       },
        	            	+       m: (sync.Mutex) {
        	            	+        _: (sync.noCopy) {
        	            	+        },
        	            	+        mu: (sync.Mutex) {
        	            	+         state: (int32) 0,
        	            	+         sema: (uint32) 0
        	            	+        }
        	            	+       }
        	            	+      },
        	            	+      has: (map[protoreflect.Name]int) <nil>
        	            	+     },
        	            	+     ReservedRanges: (filedesc.FieldRanges) {
        	            	+      List: ([][2]protowire.Number) <nil>,
        	            	+      once: (sync.Once) {
        	            	+       _: (sync.noCopy) {
        	            	+       },
        	            	+       done: (atomic.Bool) {
        	            	+        _: (atomic.noCopy) {
        	            	+        },
        	            	+        v: (uint32) 0
        	            	+       },
        	            	+       m: (sync.Mutex) {
        	            	+        _: (sync.noCopy) {
        	            	+        },
        	            	+        mu: (sync.Mutex) {
        	            	+         state: (int32) 0,
        	            	+         sema: (uint32) 0
        	            	+        }
        	            	+       }
        	            	+      },
        	            	+      sorted: ([][2]protowire.Number) <nil>
        	            	+     },
        	            	+     RequiredNumbers: (filedesc.FieldNumbers) {
        	            	+      List: ([]protowire.Number) <nil>,
        	            	+      once: (sync.Once) {
        	            	+       _: (sync.noCopy) {
        	            	+       },
        	            	+       done: (atomic.Bool) {
        	            	+        _: (atomic.noCopy) {
        	            	+        },
        	            	+        v: (uint32) 0
        	            	+       },
        	            	+       m: (sync.Mutex) {
        	            	+        _: (sync.noCopy) {
        	            	+        },
        	            	+        mu: (sync.Mutex) {
        	            	+         state: (int32) 0,
        	            	+         sema: (uint32) 0
        	            	+        }
        	            	+       }
        	            	+      },
        	            	+      has: (map[protowire.Number]struct {}) <nil>
        	            	+     },
        	            	+     ExtensionRanges: (filedesc.FieldRanges) {
        	            	+      List: ([][2]protowire.Number) <nil>,
        	            	+      once: (sync.Once) {
        	            	+       _: (sync.noCopy) {
        	            	+       },
        	            	+       done: (atomic.Bool) {
        	            	+        _: (atomic.noCopy) {
        	            	+        },
        	            	+        v: (uint32) 0
        	            	+       },
        	            	+       m: (sync.Mutex) {
        	            	+        _: (sync.noCopy) {
        	            	+        },
        	            	+        mu: (sync.Mutex) {
        	            	+         state: (int32) 0,
        	            	+         sema: (uint32) 0
        	            	+        }
        	            	+       }
        	            	+      },
        	            	+      sorted: ([][2]protowire.Number) <nil>
        	            	+     },
        	            	+     ExtensionRangeOptions: ([]func() protoreflect.ProtoMessage) <nil>
        	            	+    })
        	            	+   }),
        	            	+   Exporter: (impl.exporter) <nil>,
        	            	+   OneofWrappers: ([]interface {}) <nil>,
        	            	+   initMu: (sync.Mutex) {
        	            	+    _: (sync.noCopy) {
        	            	+    },
        	            	+    mu: (sync.Mutex) {
        	            	+     state: (int32) 0,
        	            	+     sema: (uint32) 0
        	            	+    }
        	            	+   },
        	            	+   initDone: (uint32) 1,
        	            	+   reflectMessageInfo: (impl.reflectMessageInfo) {
        	            	+    fields: (map[protowire.Number]*impl.fieldInfo) (len=2) {
        	            	+     (protowire.Number) 1: (*impl.fieldInfo)({
        	            	+      fieldDesc: (*filedesc.Field)({
        	            	+       Base: (filedesc.Base) {
        	            	+        L0: (filedesc.BaseL0) {
        	            	+         FullName: (protoreflect.FullName) (len=33) "google.protobuf.Timestamp.seconds",
        	            	+         ParentFile: (*filedesc.File)({
        	            	+          fileRaw: (filedesc.fileRaw) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          L1: (filedesc.FileL1) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          once: (uint32) 1,
        	            	+          mu: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          L2: (*filedesc.FileL2)({
        	            	+           <max depth reached>
        	            	+          })
        	            	+         }),
        	            	+         Parent: (*filedesc.Message)(<already shown>),
        	            	+         Index: (int) 0
        	            	+        }
        	            	+       },
        	            	+       L1: (filedesc.FieldL1) {
        	            	+        Options: (func() protoreflect.ProtoMessage) <nil>,
        	            	+        Number: (protowire.Number) 1,
        	            	+        Cardinality: (protoreflect.Cardinality) 1,
        	            	+        Kind: (protoreflect.Kind) 3,
        	            	+        StringName: (filedesc.stringName) {
        	            	+         hasJSON: (bool) true,
        	            	+         once: (sync.Once) {
        	            	+          _: (sync.noCopy) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          done: (atomic.Bool) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          m: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         nameJSON: (string) (len=7) "seconds",
        	            	+         nameText: (string) ""
        	            	+        },
        	            	+        IsProto3Optional: (bool) false,
        	            	+        IsLazy: (bool) false,
        	            	+        Default: (filedesc.defaultValue) {
        	            	+         has: (bool) false,
        	            	+         val: (protoreflect.Value) {
        	            	+          DoNotCompare: (pragma.DoNotCompare) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          typ: (unsafe.Pointer) <nil>,
        	            	+          ptr: (unsafe.Pointer) <nil>,
        	            	+          num: (uint64) 0
        	            	+         },
        	            	+         enum: (protoreflect.EnumValueDescriptor) <nil>,
        	            	+         bytes: ([]uint8) <nil>
        	            	+        },
        	            	+        ContainingOneof: (protoreflect.OneofDescriptor) <nil>,
        	            	+        Enum: (protoreflect.EnumDescriptor) <nil>,
        	            	+        Message: (protoreflect.MessageDescriptor) <nil>,
        	            	+        EditionFeatures: (filedesc.EditionFeatures) {
        	            	+         StripEnumPrefix: (int) 1,
        	            	+         IsFieldPresence: (bool) false,
        	            	+         IsLegacyRequired: (bool) false,
        	            	+         IsOpenEnum: (bool) true,
        	            	+         IsPacked: (bool) true,
        	            	+         IsUTF8Validated: (bool) true,
        	            	+         IsDelimitedEncoded: (bool) false,
        	            	+         IsJSONCompliant: (bool) true,
        	            	+         GenerateLegacyUnmarshalJSON: (bool) false,
        	            	+         APILevel: (int) 0
        	            	+        }
        	            	+       }
        	            	+      }),
        	            	+      has: (func(impl.pointer) bool) 0xADDR,
        	            	+      clear: (func(impl.pointer)) 0xADDR,
        	            	+      get: (func(impl.pointer) protoreflect.Value) 0xADDR,
        	            	+      set: (func(impl.pointer, protoreflect.Value)) 0xADDR,
        	            	+      mutable: (func(impl.pointer) protoreflect.Value) <nil>,
        	            	+      newMessage: (func() protoreflect.Message) <nil>,
        	            	+      newField: (func() protoreflect.Value) 0xADDR
        	            	+     }),
        	            	+     (protowire.Number) 2: (*impl.fieldInfo)({
        	            	+      fieldDesc: (*filedesc.Field)({
        	            	+       Base: (filedesc.Base) {
        	            	+        L0: (filedesc.BaseL0) {
        	            	+         FullName: (protoreflect.FullName) (len=31) "google.protobuf.Timestamp.nanos",
        	            	+         ParentFile: (*filedesc.File)({
        	            	+          fileRaw: (filedesc.fileRaw) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          L1: (filedesc.FileL1) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          once: (uint32) 1,
        	            	+          mu: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          L2: (*filedesc.FileL2)({
        	            	+           <max depth reached>
        	            	+          })
        	            	+         }),
        	            	+         Parent: (*filedesc.Message)(<already shown>),
        	            	+         Index: (int) 1
        	            	+        }
        	            	+       },
        	            	+       L1: (filedesc.FieldL1) {
        	            	+        Options: (func() protoreflect.ProtoMessage) <nil>,
        	            	+        Number: (protowire.Number) 2,
        	            	+        Cardinality: (protoreflect.Cardinality) 1,
        	            	+        Kind: (protoreflect.Kind) 5,
        	            	+        StringName: (filedesc.stringName) {
        	            	+         hasJSON: (bool) true,
        	            	+         once: (sync.Once) {
        	            	+          _: (sync.noCopy) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          done: (atomic.Bool) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          m: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         nameJSON: (string) (len=5) "nanos",
        	            	+         nameText: (string) ""
        	            	+        },
        	            	+        IsProto3Optional: (bool) false,
        	            	+        IsLazy: (bool) false,
        	            	+        Default: (filedesc.defaultValue) {
        	            	+         has: (bool) false,
        	            	+         val: (protoreflect.Value) {
        	            	+          DoNotCompare: (pragma.DoNotCompare) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          typ: (unsafe.Pointer) <nil>,
        	            	+          ptr: (unsafe.Pointer) <nil>,
        	            	+          num: (uint64) 0
        	            	+         },
        	            	+         enum: (protoreflect.EnumValueDescriptor) <nil>,
        	            	+         bytes: ([]uint8) <nil>
        	            	+        },
        	            	+        ContainingOneof: (protoreflect.OneofDescriptor) <nil>,
        	            	+        Enum: (protoreflect.EnumDescriptor) <nil>,
        	            	+        Message: (protoreflect.MessageDescriptor) <nil>,
        	            	+        EditionFeatures: (filedesc.EditionFeatures) {
        	            	+         StripEnumPrefix: (int) 1,
        	            	+         IsFieldPresence: (bool) false,
        	            	+         IsLegacyRequired: (bool) false,
        	            	+         IsOpenEnum: (bool) true,
        	            	+         IsPacked: (bool) true,
        	            	+         IsUTF8Validated: (bool) true,
        	            	+         IsDelimitedEncoded: (bool) false,
        	            	+         IsJSONCompliant: (bool) true,
        	            	+         GenerateLegacyUnmarshalJSON: (bool) false,
        	            	+         APILevel: (int) 0
        	            	+        }
        	            	+       }
        	            	+      }),
        	            	+      has: (func(impl.pointer) bool) 0xADDR,
        	            	+      clear: (func(impl.pointer)) 0xADDR,
        	            	+      get: (func(impl.pointer) protoreflect.Value) 0xADDR,
        	            	+      set: (func(impl.pointer, protoreflect.Value)) 0xADDR,
        	            	+      mutable: (func(impl.pointer) protoreflect.Value) <nil>,
        	            	+      newMessage: (func() protoreflect.Message) <nil>,
        	            	+      newField: (func() protoreflect.Value) 0xADDR
        	            	+     })
        	            	+    },
        	            	+    oneofs: (map[protoreflect.Name]*impl.oneofInfo) {
        	            	+    },
        	            	+    fieldTypes: (map[protowire.Number]interface {}) <nil>,
        	            	+    denseFields: ([]*impl.fieldInfo) (len=4) {
        	            	+     (*impl.fieldInfo)(<nil>),
        	            	+     (*impl.fieldInfo)({
        	            	+      fieldDesc: (*filedesc.Field)({
        	            	+       Base: (filedesc.Base) {
        	            	+        L0: (filedesc.BaseL0) {
        	            	+         FullName: (protoreflect.FullName) (len=33) "google.protobuf.Timestamp.seconds",
        	            	+         ParentFile: (*filedesc.File)({
        	            	+          fileRaw: (filedesc.fileRaw) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          L1: (filedesc.FileL1) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          once: (uint32) 1,
        	            	+          mu: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          L2: (*filedesc.FileL2)({
        	            	+           <max depth reached>
        	            	+          })
        	            	+         }),
        	            	+         Parent: (*filedesc.Message)(<already shown>),
        	            	+         Index: (int) 0
        	            	+        }
        	            	+       },
        	            	+       L1: (filedesc.FieldL1) {
        	            	+        Options: (func() protoreflect.ProtoMessage) <nil>,
        	            	+        Number: (protowire.Number) 1,
        	            	+        Cardinality: (protoreflect.Cardinality) 1,
        	            	+        Kind: (protoreflect.Kind) 3,
        	            	+        StringName: (filedesc.stringName) {
        	            	+         hasJSON: (bool) true,
        	            	+         once: (sync.Once) {
        	            	+          _: (sync.noCopy) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          done: (atomic.Bool) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          m: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         nameJSON: (string) (len=7) "seconds",
        	            	+         nameText: (string) ""
        	            	+        },
        	            	+        IsProto3Optional: (bool) false,
        	            	+        IsLazy: (bool) false,
        	            	+        Default: (filedesc.defaultValue) {
        	            	+         has: (bool) false,
        	            	+         val: (protoreflect.Value) {
        	            	+          DoNotCompare: (pragma.DoNotCompare) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          typ: (unsafe.Pointer) <nil>,
        	            	+          ptr: (unsafe.Pointer) <nil>,
        	            	+          num: (uint64) 0
        	            	+         },
        	            	+         enum: (protoreflect.EnumValueDescriptor) <nil>,
        	            	+         bytes: ([]uint8) <nil>
        	            	+        },
        	            	+        ContainingOneof: (protoreflect.OneofDescriptor) <nil>,
        	            	+        Enum: (protoreflect.EnumDescriptor) <nil>,
        	            	+        Message: (protoreflect.MessageDescriptor) <nil>,
        	            	+        EditionFeatures: (filedesc.EditionFeatures) {
        	            	+         StripEnumPrefix: (int) 1,
        	            	+         IsFieldPresence: (bool) false,
        	            	+         IsLegacyRequired: (bool) false,
        	            	+         IsOpenEnum: (bool) true,
        	            	+         IsPacked: (bool) true,
        	            	+         IsUTF8Validated: (bool) true,
        	            	+         IsDelimitedEncoded: (bool) false,
        	            	+         IsJSONCompliant: (bool) true,
        	            	+         GenerateLegacyUnmarshalJSON: (bool) false,
        	            	+         APILevel: (int) 0
        	            	+        }
        	            	+       }
        	            	+      }),
        	            	+      has: (func(impl.pointer) bool) 0xADDR,
        	            	+      clear: (func(impl.pointer)) 0xADDR,
        	            	+      get: (func(impl.pointer) protoreflect.Value) 0xADDR,
        	            	+      set: (func(impl.pointer, protoreflect.Value)) 0xADDR,
        	            	+      mutable: (func(impl.pointer) protoreflect.Value) <nil>,
        	            	+      newMessage: (func() protoreflect.Message) <nil>,
        	            	+      newField: (func() protoreflect.Value) 0xADDR
        	            	+     }),
        	            	+     (*impl.fieldInfo)({
        	            	+      fieldDesc: (*filedesc.Field)({
        	            	+       Base: (filedesc.Base) {
        	            	+        L0: (filedesc.BaseL0) {
        	            	+         FullName: (protoreflect.FullName) (len=31) "google.protobuf.Timestamp.nanos",
        	            	+         ParentFile: (*filedesc.File)({
        	            	+          fileRaw: (filedesc.fileRaw) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          L1: (filedesc.FileL1) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          once: (uint32) 1,
        	            	+          mu: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          L2: (*filedesc.FileL2)({
        	            	+           <max depth reached>
        	            	+          })
        	            	+         }),
        	            	+         Parent: (*filedesc.Message)(<already shown>),
        	            	+         Index: (int) 1
        	            	+        }
        	            	+       },
        	            	+       L1: (filedesc.FieldL1) {
        	            	+        Options: (func() protoreflect.ProtoMessage) <nil>,
        	            	+        Number: (protowire.Number) 2,
        	            	+        Cardinality: (protoreflect.Cardinality) 1,
        	            	+        Kind: (protoreflect.Kind) 5,
        	            	+        StringName: (filedesc.stringName) {
        	            	+         hasJSON: (bool) true,
        	            	+         once: (sync.Once) {
        	            	+          _: (sync.noCopy) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          done: (atomic.Bool) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          m: (sync.Mutex) {
        	            	+           <max depth reached>
        	            	+          }
        	            	+         },
        	            	+         nameJSON: (string) (len=5) "nanos",
        	            	+         nameText: (string) ""
        	            	+        },
        	            	+        IsProto3Optional: (bool) false,
        	            	+        IsLazy: (bool) false,
        	            	+        Default: (filedesc.defaultValue) {
        	            	+         has: (bool) false,
        	            	+         val: (protoreflect.Value) {
        	            	+          DoNotCompare: (pragma.DoNotCompare) {
        	            	+           <max depth reached>
        	            	+          },
        	            	+          typ: (unsafe.Pointer) <nil>,
        	            	+          ptr: (unsafe.Pointer) <nil>,
        	            	+          num: (uint64) 0
        	            	+         },
        	            	+         enum: (protoreflect.EnumValueDescriptor) <nil>,
        	            	+         bytes: ([]uint8) <nil>
        	            	+        },
        	            	+        ContainingOneof: (protoreflect.OneofDescriptor) <nil>,
        	            	+        Enum: (protoreflect.EnumDescriptor) <nil>,
        	            	+        Message: (protoreflect.MessageDescriptor) <nil>,
        	            	+        EditionFeatures: (filedesc.EditionFeatures) {
        	            	+         StripEnumPrefix: (int) 1,
        	            	+         IsFieldPresence: (bool) false,
        	            	+         IsLegacyRequired: (bool) false,
        	            	+         IsOpenEnum: (bool) true,
        	            	+         IsPacked: (bool) true,
        	            	+         IsUTF8Validated: (bool) true,
        	            	+         IsDelimitedEncoded: (bool) false,
        	            	+         IsJSONCompliant: (bool) true,
        	            	+         GenerateLegacyUnmarshalJSON: (bool) false,
        	            	+         APILevel: (int) 0
        	            	+        }
        	            	+       }
        	            	+      }),
        	            	+      has: (func(impl.pointer) bool) 0xADDR,
        	            	+      clear: (func(impl.pointer)) 0xADDR,
        	            	+      get: (func(impl.pointer) protoreflect.Value) 0xADDR,
        	            	+      set: (func(impl.pointer, protoreflect.Value)) 0xADDR,
        	            	+      mutable: (func(impl.pointer) protoreflect.Value) <nil>,
        	            	+      newMessage: (func() protoreflect.Message) <nil>,
        	            	+      newField: (func() protoreflect.Value) 0xADDR
        	            	+     }),
        	            	+     (*impl.fieldInfo)(<nil>)
        	            	+    },
        	            	+    rangeInfos: <elided: order varies>
        	            	+    getUnknown: (func(impl.pointer) protoreflect.RawFields) 0xADDR,
        	            	+    setUnknown: (func(impl.pointer, protoreflect.RawFields)) 0xADDR,
        	            	+    extensionMap: (func(impl.pointer) *impl.extensionMap) 0xADDR,
        	            	+    nilMessage: (impl.atomicNilMessage) {
        	            	+     p: (unsafe.Pointer) <nil>
        	            	+    }
        	            	+   },
        	            	+   coderMessageInfo: (impl.coderMessageInfo) {
        	            	+    methods: (struct { pragma.NoUnkeyedLiterals; Flags uint64; Size func(struct { pragma.NoUnkeyedLiterals; Message protoreflect.Message; Flags uint8 }) struct { pragma.NoUnkeyedLiterals; Size int }; Marshal func(struct { pragma.NoUnkeyedLiterals; Message protoreflect.Message; Buf []uint8; Flags uint8 }) (struct { pragma.NoUnkeyedLiterals; Buf []uint8 }, error); Unmarshal func(struct { pragma.NoUnkeyedLiterals; Message protoreflect.Message; Buf []uint8; Flags uint8; Resolver interface { FindExtensionByName(protoreflect.FullName) (protoreflect.ExtensionType, error); FindExtensionByNumber(protoreflect.FullName, protowire.Number) (protoreflect.ExtensionType, error) }; Depth int }) (struct { pragma.NoUnkeyedLiterals; Flags uint8 }, error); Merge func(struct { pragma.NoUnkeyedLiterals; Source protoreflect.Message; Destination protoreflect.Message }) struct { pragma.NoUnkeyedLiterals; Flags uint8 }; CheckInitialized func(struct { pragma.NoUnkeyedLiterals; Message protoreflect.Message }) (struct { pragma.NoUnkeyedLiterals }, error); Equal func(struct { pragma.NoUnkeyedLiterals; MessageA protoreflect.Message; MessageB protoreflect.Message }) struct { pragma.NoUnkeyedLiterals; Equal bool } }) {
        	            	+     NoUnkeyedLiterals: (pragma.NoUnkeyedLiterals) {
        	            	+     },
        	            	+     Flags: (uint64) 3,
        	            	+     Size: (func(struct { pragma.NoUnkeyedLiterals; Message protoreflect.Message; Flags uint8 }) struct { pragma.NoUnkeyedLiterals; Size int }) 0xADDR,
        	            	+     Marshal: (func(struct { pragma.NoUnkeyedLiterals; Message protoreflect.Message; Buf []uint8; Flags uint8 }) (struct { pragma.NoUnkeyedLiterals; Buf []uint8 }, error)) 0xADDR,
        	            	+     Unmarshal: (func(struct { pragma.NoUnkeyedLiterals; Message protoreflect.Message; Buf []uint8; Flags uint8; Resolver interface { FindExtensionByName(protoreflect.FullName) (protoreflect.ExtensionType, error); FindExtensionByNumber(protoreflect.FullName, protowire.Number) (protoreflect.ExtensionType, error) }; Depth int }) (struct { pragma.NoUnkeyedLiterals; Flags uint8 }, error)) 0xADDR,
        	            	+     Merge: (func(struct { pragma.NoUnkeyedLiterals; Source protoreflect.Message; Destination protoreflect.Message }) struct { pragma.NoUnkeyedLiterals; Flags uint8 }) 0xADDR,
        	            	+     CheckInitialized: (func(struct { pragma.NoUnkeyedLiterals; Message protoreflect.Message }) (struct { pragma.NoUnkeyedLiterals }, error)) 0xADDR,
        	            	+     Equal: (func(struct { pragma.NoUnkeyedLiterals; MessageA protoreflect.Message; MessageB protoreflect.Message }) struct { pragma.NoUnkeyedLiterals; Equal bool }) 0xADDR
        	            	+    },
        	            	+    orderedCoderFields: ([]*impl.coderFieldInfo) (len=2) {
        	            	+     (*impl.coderFieldInfo)({
        	            	+      funcs: (impl.pointerCoderFuncs) {
        	            	+       mi: (*impl.MessageInfo)(<nil>),
        	            	+       size: (func(impl.pointer, *impl.coderFieldInfo, impl.marshalOptions) int) 0xADDR,
        	            	+       marshal: (func([]uint8, impl.pointer, *impl.coderFieldInfo, impl.marshalOptions) ([]uint8, error)) 0xADDR,
        	            	+       unmarshal: (func([]uint8, impl.pointer, protowire.Type, *impl.coderFieldInfo, impl.unmarshalOptions) (impl.unmarshalOutput, error)) 0xADDR,
        	            	+       isInit: (func(impl.pointer, *impl.coderFieldInfo) error) <nil>,
        	            	+       merge: (func(impl.pointer, impl.pointer, *impl.coderFieldInfo, impl.mergeOptions)) 0xADDR
        	            	+      },
        	            	+      mi: (*impl.MessageInfo)(<nil>),
        	            	+      ft: (*reflect.rtype)({
        	            	+       t: (abi.Type) {
        	            	+        Size_: (uintptr) 0x8,
        	            	+        PtrBytes: (uintptr) <nil>,
        	            	+        Hash: (uint32) 1713971779,
        	            	+        TFlag: (abi.TFlag) 15,
        	            	+        Align_: (uint8) 8,
        	            	+        FieldAlign_: (uint8) 8,
        	            	+        Kind_: (abi.Kind) 6,
        	            	+        Equal: (func(unsafe.Pointer, unsafe.Pointer) bool) 0xADDR,
        	            	+        GCData: (*uint8)(0),
        	            	+        Str: (abi.NameOff) 325000,
        	            	+        PtrToThis: (abi.TypeOff) 83240
        	            	+       }
        	            	+      }),
        	            	+      validation: (impl.validationInfo) {
        	            	+       mi: (*impl.MessageInfo)(<nil>),
        	            	+       typ: (impl.validationType) 7,
        	            	+       keyType: (impl.validationType) 0,
        	            	+       valType: (impl.validationType) 0,
        	            	+       requiredBit: (uint64) 0
        	            	+      },
        	            	+      num: (protowire.Number) 1,
        	            	+      offset: (impl.offset) 0x8,
        	            	+      wiretag: (uint64) 8,
        	            	+      tagsize: (int) 1,
        	            	+      isPointer: (bool) false,
        	            	+      isRequired: (bool) false,
        	            	+      isLazy: (bool) false,
        	            	+      presenceIndex: (uint32) 4294967295
        	            	+     }),
        	            	+     (*impl.coderFieldInfo)({
        	            	+      funcs: (impl.pointerCoderFuncs) {
        	            	+       mi: (*impl.MessageInfo)(<nil>),
        	            	+       size: (func(impl.pointer, *impl.coderFieldInfo, impl.marshalOptions) int) 0xADDR,
        	            	+       marshal: (func([]uint8, impl.pointer, *impl.coderFieldInfo, impl.marshalOptions) ([]uint8, error)) 0xADDR,
        	            	+       unmarshal: (func([]uint8, impl.pointer, protowire.Type, *impl.coderFieldInfo, impl.unmarshalOptions) (impl.unmarshalOutput, error)) 0xADDR,
        	            	+       isInit: (func(impl.pointer, *impl.coderFieldInfo) error) <nil>,
        	            	+       merge: (func(impl.pointer, impl.pointer, *impl.coderFieldInfo, impl.mergeOptions)) 0xADDR
        	            	+      },
        	            	+      mi: (*impl.MessageInfo)(<nil>),
        	            	+      ft: (*reflect.rtype)({
        	            	+       t: (abi.Type) {
        	            	+        Size_: (uintptr) 0x4,
        	            	+        PtrBytes: (uintptr) <nil>,
        	            	+        Hash: (uint32) 2484257786,
        	            	+        TFlag: (abi.TFlag) 15,
        	            	+        Align_: (uint8) 4,
        	            	+        FieldAlign_: (uint8) 4,
        	            	+        Kind_: (abi.Kind) 5,
        	            	+        Equal: (func(unsafe.Pointer, unsafe.Pointer) bool) 0xADDR,
        	            	+        GCData: (*uint8)(0),
        	            	+        Str: (abi.NameOff) 324992,
        	            	+        PtrToThis: (abi.TypeOff) 83184
        	            	+       }
        	            	+      }),
        	            	+      validation: (impl.validationInfo) {
        	            	+       mi: (*impl.MessageInfo)(<nil>),
        	            	+       typ: (impl.validationType) 7,
        	            	+       keyType: (impl.validationType) 0,
        	            	+       valType: (impl.validationType) 0,
        	            	+       requiredBit: (uint64) 0
        	            	+      },
        	            	+      num: (protowire.Number) 2,
        	            	+      offset: (impl.offset) 0x10,
        	            	+      wiretag: (uint64) 16,
        	            	+      tagsize: (int) 1,
        	            	+      isPointer: (bool) false,
        	            	+      isRequired: (bool) false,
        	            	+      isLazy: (bool) false,
        	            	+      presenceIndex: (uint32) 4294967295
        	            	+     })
        	            	+    },
        	            	+    denseCoderFields: ([]*impl.coderFieldInfo) (len=3) {
        	            	+     (*impl.coderFieldInfo)(<nil>),
        	            	+     (*impl.coderFieldInfo)({
        	            	+      funcs: (impl.pointerCoderFuncs) {
        	            	+       mi: (*impl.MessageInfo)(<nil>),
        	            	+       size: (func(impl.pointer, *impl.coderFieldInfo, impl.marshalOptions) int) 0xADDR,
        	            	+       marshal: (func([]uint8, impl.pointer, *impl.coderFieldInfo, impl.marshalOptions) ([]uint8, error)) 0xADDR,
        	            	+       unmarshal: (func([]uint8, impl.pointer, protowire.Type, *impl.coderFieldInfo, impl.unmarshalOptions) (impl.unmarshalOutput, error)) 0xADDR,
        	            	+       isInit: (func(impl.pointer, *impl.coderFieldInfo) error) <nil>,
        	            	+       merge: (func(impl.pointer, impl.pointer, *impl.coderFieldInfo, impl.mergeOptions)) 0xADDR
        	            	+      },
        	            	+      mi: (*impl.MessageInfo)(<nil>),
        	            	+      ft: (*reflect.rtype)({
        	            	+       t: (abi.Type) {
        	            	+        Size_: (uintptr) 0x8,
        	            	+        PtrBytes: (uintptr) <nil>,
        	            	+        Hash: (uint32) 1713971779,
        	            	+        TFlag: (abi.TFlag) 15,
        	            	+        Align_: (uint8) 8,
        	            	+        FieldAlign_: (uint8) 8,
        	            	+        Kind_: (abi.Kind) 6,
        	            	+        Equal: (func(unsafe.Pointer, unsafe.Pointer) bool) 0xADDR,
        	            	+        GCData: (*uint8)(0),
        	            	+        Str: (abi.NameOff) 325000,
        	            	+        PtrToThis: (abi.TypeOff) 83240
        	            	+       }
        	            	+      }),
        	            	+      validation: (impl.validationInfo) {
        	            	+       mi: (*impl.MessageInfo)(<nil>),
        	            	+       typ: (impl.validationType) 7,
        	            	+       keyType: (impl.validationType) 0,
        	            	+       valType: (impl.validationType) 0,
        	            	+       requiredBit: (uint64) 0
        	            	+      },
        	            	+      num: (protowire.Number) 1,
        	            	+      offset: (impl.offset) 0x8,
        	            	+      wiretag: (uint64) 8,
        	            	+      tagsize: (int) 1,
        	            	+      isPointer: (bool) false,
        	            	+      isRequired: (bool) false,
        	            	+      isLazy: (bool) false,
        	            	+      presenceIndex: (uint32) 4294967295
        	            	+     }),
        	            	+     (*impl.coderFieldInfo)({
        	            	+      funcs: (impl.pointerCoderFuncs) {
        	            	+       mi: (*impl.MessageInfo)(<nil>),
        	            	+       size: (func(impl.pointer, *impl.coderFieldInfo, impl.marshalOptions) int) 0xADDR,
        	            	+       marshal: (func([]uint8, impl.pointer, *impl.coderFieldInfo, impl.marshalOptions) ([]uint8, error)) 0xADDR,
        	            	+       unmarshal: (func([]uint8, impl.pointer, protowire.Type, *impl.coderFieldInfo, impl.unmarshalOptions) (impl.unmarshalOutput, error)) 0xADDR,
        	            	+       isInit: (func(impl.pointer, *impl.coderFieldInfo) error) <nil>,
        	            	+       merge: (func(impl.pointer, impl.pointer, *impl.coderFieldInfo, impl.mergeOptions)) 0xADDR
        	            	+      },
        	            	+      mi: (*impl.MessageInfo)(<nil>),
        	            	+      ft: (*reflect.rtype)({
        	            	+       t: (abi.Type) {
        	            	+        Size_: (uintptr) 0x4,
        	            	+        PtrBytes: (uintptr) <nil>,
        	            	+        Hash: (uint32) 2484257786,
        	            	+        TFlag: (abi.TFlag) 15,
        	            	+        Align_: (uint8) 4,
        	            	+        FieldAlign_: (uint8) 4,
        	            	+        Kind_: (abi.Kind) 5,
        	            	+        Equal: (func(unsafe.Pointer, unsafe.Pointer) bool) 0xADDR,
        	            	+        GCData: (*uint8)(0),
        	            	+        Str: (abi.NameOff) 324992,
        	            	+        PtrToThis: (abi.TypeOff) 83184
        	            	+       }
        	            	+      }),
        	            	+      validation: (impl.validationInfo) {
        	            	+       mi: (*impl.MessageInfo)(<nil>),
        	            	+       typ: (impl.validationType) 7,
        	            	+       keyType: (impl.validationType) 0,
        	            	+       valType: (impl.validationType) 0,
        	            	+       requiredBit: (uint64) 0
        	            	+      },
        	            	+      num: (protowire.Number) 2,
        	            	+      offset: (impl.offset) 0x10,
        	            	+      wiretag: (uint64) 16,
        	            	+      tagsize: (int) 1,
        	            	+      isPointer: (bool) false,
        	            	+      isRequired: (bool) false,
        	            	+      isLazy: (bool) false,
        	            	+      presenceIndex: (uint32) 4294967295
        	            	+     })
        	            	+    },
        	            	+    coderFields: (map[protowire.Number]*impl.coderFieldInfo) (len=2) {
        	            	+     (protowire.Number) 1: (*impl.coderFieldInfo)({
        	            	+      funcs: (impl.pointerCoderFuncs) {
        	            	+       mi: (*impl.MessageInfo)(<nil>),
        	            	+       size: (func(impl.pointer, *impl.coderFieldInfo, impl.marshalOptions) int) 0xADDR,
        	            	+       marshal: (func([]uint8, impl.pointer, *impl.coderFieldInfo, impl.marshalOptions) ([]uint8, error)) 0xADDR,
        	            	+       unmarshal: (func([]uint8, impl.pointer, protowire.Type, *impl.coderFieldInfo, impl.unmarshalOptions) (impl.unmarshalOutput, error)) 0xADDR,
        	            	+       isInit: (func(impl.pointer, *impl.coderFieldInfo) error) <nil>,
        	            	+       merge: (func(impl.pointer, impl.pointer, *impl.coderFieldInfo, impl.mergeOptions)) 0xADDR
        	            	+      },
        	            	+      mi: (*impl.MessageInfo)(<nil>),
        	            	+      ft: (*reflect.rtype)({
        	            	+       t: (abi.Type) {
        	            	+        Size_: (uintptr) 0x8,
        	            	+        PtrBytes: (uintptr) <nil>,
        	            	+        Hash: (uint32) 1713971779,
        	            	+        TFlag: (abi.TFlag) 15,
        	            	+        Align_: (uint8) 8,
        	            	+        FieldAlign_: (uint8) 8,
        	            	+        Kind_: (abi.Kind) 6,
        	            	+        Equal: (func(unsafe.Pointer, unsafe.Pointer) bool) 0xADDR,
        	            	+        GCData: (*uint8)(0),
        	            	+        Str: (abi.NameOff) 325000,
        	            	+        PtrToThis: (abi.TypeOff) 83240
        	            	+       }
        	            	+      }),
        	            	+      validation: (impl.validationInfo) {
        	            	+       mi: (*impl.MessageInfo)(<nil>),
        	            	+       typ: (impl.validationType) 7,
        	            	+       keyType: (impl.validationType) 0,
        	            	+       valType: (impl.validationType) 0,
        	            	+       requiredBit: (uint64) 0
        	            	+      },
        	            	+      num: (protowire.Number) 1,
        	            	+      offset: (impl.offset) 0x8,
        	            	+      wiretag: (uint64) 8,
        	            	+      tagsize: (int) 1,
        	            	+      isPointer: (bool) false,
        	            	+      isRequired: (bool) false,
        	            	+      isLazy: (bool) false,
        	            	+      presenceIndex: (uint32) 4294967295
        	            	+     }),
        	            	+     (protowire.Number) 2: (*impl.coderFieldInfo)({
        	            	+      funcs: (impl.pointerCoderFuncs) {
        	            	+       mi: (*impl.MessageInfo)(<nil>),
        	            	+       size: (func(impl.pointer, *impl.coderFieldInfo, impl.marshalOptions) int) 0xADDR,
        	            	+       marshal: (func([]uint8, impl.pointer, *impl.coderFieldInfo, impl.marshalOptions) ([]uint8, error)) 0xADDR,
        	            	+       unmarshal: (func([]uint8, impl.pointer, protowire.Type, *impl.coderFieldInfo, impl.unmarshalOptions) (impl.unmarshalOutput, error)) 0xADDR,
        	            	+       isInit: (func(impl.pointer, *impl.coderFieldInfo) error) <nil>,
        	            	+       merge: (func(impl.pointer, impl.pointer, *impl.coderFieldInfo, impl.mergeOptions)) 0xADDR
        	            	+      },
        	            	+      mi: (*impl.MessageInfo)(<nil>),
        	            	+      ft: (*reflect.rtype)({
        	            	+       t: (abi.Type) {
        	            	+        Size_: (uintptr) 0x4,
        	            	+        PtrBytes: (uintptr) <nil>,
        	            	+        Hash: (uint32) 2484257786,
        	            	+        TFlag: (abi.TFlag) 15,
        	            	+        Align_: (uint8) 4,
        	            	+        FieldAlign_: (uint8) 4,
        	            	+        Kind_: (abi.Kind) 5,
        	            	+        Equal: (func(unsafe.Pointer, unsafe.Pointer) bool) 0xADDR,
        	            	+        GCData: (*uint8)(0),
        	            	+        Str: (abi.NameOff) 324992,
        	            	+        PtrToThis: (abi.TypeOff) 83184
        	            	+       }
        	            	+      }),
        	            	+      validation: (impl.validationInfo) {
        	            	+       mi: (*impl.MessageInfo)(<nil>),
        	            	+       typ: (impl.validationType) 7,
        	            	+       keyType: (impl.validationType) 0,
        	            	+       valType: (impl.validationType) 0,
        	            	+       requiredBit: (uint64) 0
        	            	+      },
        	            	+      num: (protowire.Number) 2,
        	            	+      offset: (impl.offset) 0x10,
        	            	+      wiretag: (uint64) 16,
        	            	+      tagsize: (int) 1,
        	            	+      isPointer: (bool) false,
        	            	+      isRequired: (bool) false,
        	            	+      isLazy: (bool) false,
        	            	+      presenceIndex: (uint32) 4294967295
        	            	+     })
        	            	+    },
        	            	+    sizecacheOffset: (impl.offset) 0x30,
        	            	+    unknownOffset: (impl.offset) 0x18,
        	            	+    unknownPtrKind: (bool) false,
        	            	+    extensionOffset: (impl.offset) 0xADDR,
        	            	+    needsInitCheck: (bool) false,
        	            	+    isMessageSet: (bool) false,
        	            	+    numRequiredFields: (uint8) 0,
        	            	+    lazyOffset: (impl.offset) 0xADDR,
        	            	+    presenceOffset: (impl.offset) 0xADDR,
        	            	+    presenceSize: (impl.presenceSize) 0
        	            	+   }
        	            	+  })
        	            	  },
        	            	@@ -13,3 +1530,3 @@
        	            	  unknownFields: ([]uint8) <nil>,
        	            	- sizeCache: (int32) 0
        	            	+ sizeCache: (int32) 7
        	            	 })
        	Test:       	TestStamp
        	Messages:   	expected the stamp to carry the time
--- FAIL: TestStamp_Diff
panic: cannot handle unexported field at {*timestamppb.Timestamp}.state:
		"google.golang.org/protobuf/types/known/timestamppb".Timestamp
	consider using "google.golang.org/protobuf/testing/protocmp".Transform to compare proto.Message types [recovered, repanicked]

goroutine N [running]:
testing.tRunner.func1.2({0xADDR, 0xADDR})
	$GOROOT/src/testing/testing.go:2125
testing.tRunner.func1()
	$GOROOT/src/testing/testing.go:2128
panic({0xADDR?, 0xADDR?})
	$GOROOT/src/runtime/panic.go:859
github.com/google/go-cmp/cmp.validator.apply({{}}, 0xADDR, {0xADDR?, 0xADDR?, 0xADDR?}, {0xADDR?, 0xADDR?, 0xADDR?})
	$GOMODCACHE/github.com/google/go-cmp@v0.7.0/cmp/options.go:256
github.com/google/go-cmp/cmp.(*state).tryOptions(0xADDR, {0xADDR?, 0xADDR?}, {0xADDR?, 0xADDR?, 0xADDR?}, {0xADDR?, 0xADDR?, 0xADDR?})
	$GOMODCACHE/github.com/google/go-cmp@v0.7.0/cmp/compare.go:306
github.com/google/go-cmp/cmp.(*state).compareAny(0xADDR, {0xADDR, 0xADDR})
	$GOMODCACHE/github.com/google/go-cmp@v0.7.0/cmp/compare.go:261
github.com/google/go-cmp/cmp.(*state).compareStruct(0xADDR, {0xADDR, 0xADDR}, {0xADDR?, 0xADDR?, 0xADDR?}, {0xADDR?, 0xADDR?, 0xADDR?})
	$GOMODCACHE/github.com/google/go-cmp@v0.7.0/cmp/compare.go:414
github.com/google/go-cmp/cmp.(*state).compareAny(0xADDR, {0xADDR, 0xADDR})
	$GOMODCACHE/github.com/google/go-cmp@v0.7.0/cmp/compare.go:289
github.com/google/go-cmp/cmp.(*state).comparePtr(0xADDR, {0xADDR, 0xADDR}, {0xADDR?, 0xADDR?, 0xADDR?}, {0xADDR?, 0xADDR?, 0xADDR?})
	$GOMODCACHE/github.com/google/go-cmp@v0.7.0/cmp/compare.go:566
github.com/google/go-cmp/cmp.(*state).compareAny(0xADDR, {0xADDR, 0xADDR})
	$GOMODCACHE/github.com/google/go-cmp@v0.7.0/cmp/compare.go:295
github.com/google/go-cmp/cmp.Diff({0xADDR, 0xADDR}, {0xADDR, 0xADDR}, {0xADDR?, 0xADDR?, 0xADDR?})
	$GOMODCACHE/github.com/google/go-cmp@v0.7.0/cmp/compare.go:122
github.com/gaqzi/bjornstack/guards/go/proto-compare/bad_test.TestStamp_Diff(0xADDR)
	./bad/event_test.go:33
testing.tRunner(0xADDR, 0xADDR)
	$GOROOT/src/testing/testing.go:2195
created by testing.(*T).Run in goroutine N
	$GOROOT/src/testing/testing.go:2260
FAIL	github.com/gaqzi/bjornstack/guards/go/proto-compare/bad
FAIL
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/proto-compare/analyzer
(exit status 0)
```

```
$ bin/proto-compare ./good/...
(exit status 0)
```

```
$ go test ./good/...
ok  	github.com/gaqzi/bjornstack/guards/go/proto-compare/good
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/event.go

```go
// Package bad stamps events with a protobuf timestamp; its test breaks
// languages/go.md test-protobuf (catalog row b-proto-compare,
// guards/go/catalog.md).
package bad

import (
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Stamp returns the wire form of t and the size it will take on the
// wire, as a sender sizing its buffer would.
func Stamp(t time.Time) (*timestamppb.Timestamp, int) {
	ts := timestamppb.New(t)
	return ts, proto.Size(ts)
}
```

### bad/event_test.go

```go
// Rule: languages/go.md test-protobuf, catalog b-proto-compare.
// require.Equal compares protobuf messages field by field, internal
// state included: proto.Size in Stamp fills the message's size cache
// and type info, so two equal timestamps compare unequal and this test
// fails on a correct Stamp with a 1500-line diff. cmp.Diff without
// protocmp.Transform panics.
package bad_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/gaqzi/bjornstack/guards/go/proto-compare/bad"
)

func TestStamp(t *testing.T) {
	at := time.Date(2026, 3, 14, 15, 9, 26, 0, time.UTC)

	got, _ := bad.Stamp(at)

	require.Equal(t, &timestamppb.Timestamp{Seconds: at.Unix()}, got, "expected the stamp to carry the time")
}

func TestStamp_Diff(t *testing.T) {
	at := time.Date(2026, 3, 14, 15, 9, 26, 0, time.UTC)

	got, _ := bad.Stamp(at)

	if diff := cmp.Diff(&timestamppb.Timestamp{Seconds: at.Unix()}, got); diff != "" {
		t.Errorf("Stamp mismatch (-want +got):\n%s", diff)
	}
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/event.go

```go
// Package good stamps events with a protobuf timestamp; its test follows
// languages/go.md test-protobuf (catalog row b-proto-compare,
// guards/go/catalog.md).
package good

import (
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Stamp returns the wire form of t and the size it will take on the
// wire, as a sender sizing its buffer would.
func Stamp(t time.Time) (*timestamppb.Timestamp, int) {
	ts := timestamppb.New(t)
	return ts, proto.Size(ts)
}
```

### good/event_test.go

```go
// Follows languages/go.md test-protobuf, catalog b-proto-compare: the
// message is compared with cmp.Diff and protocmp.Transform(), which
// compares the fields protobuf defines and ignores its internal state,
// and the message labels the sides.
package good_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/gaqzi/bjornstack/guards/go/proto-compare/good"
)

func TestStamp(t *testing.T) {
	at := time.Date(2026, 3, 14, 15, 9, 26, 0, time.UTC)

	got, _ := good.Stamp(at)

	require.Empty(t, cmp.Diff(&timestamppb.Timestamp{Seconds: at.Unix()}, got, protocmp.Transform()), "expected the stamp's seconds (-want +got)")
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/proto-compare/analyzer`.

## What the flagged code does

`bad.Stamp` is correct, yet both `bad/` tests fail (`go test ./bad/`):

- `require.Equal` on two equal `*timestamppb.Timestamp` reports "Not
  equal" with about 1540 lines of output: `proto.Size` filled the message's
  `sizeCache` and `atomicMessageInfo`, which `require.Equal` compares.
- `cmp.Diff` without the transform panics: `cannot handle unexported
  field at {*timestamppb.Timestamp}.state: ... consider using
  "google.golang.org/protobuf/testing/protocmp".Transform`.

`good/` makes the same comparison with `protocmp.Transform()` and
passes.

## Known false positives and negatives

- False negative: options spread from a variable, `cmp.Diff(want,
  got, opts...)`, are not judged, since the analyzer cannot see what
  the slice holds.
- False negative: a message passed as `any` or held in a struct field
  of an ordinary struct (`require.Equal(t, wantResp, gotResp)` where
  `resp` wraps a message) is not seen; only the argument's own type
  and its slice, array, map and pointer element types are checked.
- False positive: a type with a `ProtoReflect` method that is not a
  generated message is treated as one.
- `cmp.Diff` on plain structs is reported, as the rule means; a
  project that allows go-cmp elsewhere would need that half removed.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`guards/go/no-test-logic/README.md`): add `plugin/plugin.go`
calling `register.Plugin("protocompare", New)`, list the module in
`.custom-gcl.yml`, enable `protocompare` under
`linters.settings.custom`. Not run for this analyzer.

## Tried / didn't work

- The analysistest data uses stub packages for testify, go-cmp,
  protocmp and a generated message (`analyzer/testdata/src/...`), as
  GOPATH-mode test data cannot import the module's real dependencies.
  The real packages are exercised by `bad/` and `good/` only.
- Not tried, chosen against: matching the `proto.Message` interface by
  identity (`types.Implements` against
  `google.golang.org/protobuf/proto`). It needs the proto package loaded in the analysed package,
  and the stubs above could not provide it without copying protoreflect.
  The analyzer looks up a `ProtoReflect` method instead, at the cost of
  the false positive above.
