// Code generated for windows/arm64 by 'ccgo -ignore-unsupported-alignment -ignore-unsupported-atomic-sizes -ignore-vector-functions --winapi-no-errno -ignore-link-errors -std=gnu11 -O0 -D__extension__= -D__forceinline=static inline -D__attribute__(...)= -D__declspec(x)= -D__cdecl= -D__stdcall= -D__fastcall= -D__thiscall= -D_cdecl= -D__restrict= -D__restrict__= -D__MINGW_EXTENSION= -D_X86INTRIN_H_INCLUDED -D_X86GPRINTRIN_H_INCLUDED -D_IMMINTRIN_H_INCLUDED -D_MMINTRIN_H_INCLUDED -D_XMMINTRIN_H_INCLUDED -D_EMMINTRIN_H_INCLUDED -D_PMMINTRIN_H_INCLUDED -D_MM3DNOW_H_INCLUDED -Dfunc=func_token -Dinterface=interface_token -Dselect=select_token -Dchan=chan_token -Dgo=go_token -Dmap=map_token -Dpackage=package_token -Dtype=type_token -Dvar=var_token -Dimport=import_token -Ddefer=defer_token -Dfallthrough=fallthrough_token -Drange=range_token -I D:\a\ccgo-tree-sitter\ccgo-tree-sitter\third-party\tree-sitter-surface\src -I D:\a\ccgo-tree-sitter\ccgo-tree-sitter\third-party\tree-sitter-surface -I D:\a\ccgo-tree-sitter\ccgo-tree-sitter\third-party -I C:\Users\runneradmin\.cache\workspaced\sources\github\7349d53bdd4ab31f79a3eec0385f924117fa6d06f018e00aadd823c0dcd51ac2\lib\include -I C:\Users\runneradmin\.cache\workspaced\sources\github\7349d53bdd4ab31f79a3eec0385f924117fa6d06f018e00aadd823c0dcd51ac2\lib\src D:\a\ccgo-tree-sitter\ccgo-tree-sitter\third-party\tree-sitter-surface\src\parser.c -o grammar.go', DO NOT EDIT.

//go:build windows && arm64

package grammar_surface

import (
	"reflect"
	"unsafe"

	"modernc.org/libc"
)

var _ reflect.Type
var _ unsafe.Pointer

const ALIAS_COUNT = 2
const EXIT_FAILURE = 1
const EXIT_SUCCESS = 0
const EXTERNAL_TOKEN_COUNT = 0
const FIELD_COUNT = 0
const INTMAX_MAX = "__INTMAX_MAX__"
const INTPTR_MAX = "__INTPTR_MAX__"
const INT_FAST16_MAX = "__INT_LEAST16_MAX"
const INT_FAST16_MIN = "__INT_LEAST16_MIN"
const INT_FAST32_MAX = "__INT_LEAST32_MAX"
const INT_FAST32_MIN = "__INT_LEAST32_MIN"
const INT_FAST64_MAX = "__INT_LEAST64_MAX"
const INT_FAST64_MIN = "__INT_LEAST64_MIN"
const INT_FAST8_MAX = "__INT_LEAST8_MAX"
const INT_FAST8_MIN = "__INT_LEAST8_MIN"
const INT_LEAST16_MAX = "__INT_LEAST16_MAX"
const INT_LEAST16_MIN = "__INT_LEAST16_MIN"
const INT_LEAST32_MAX = "__INT_LEAST32_MAX"
const INT_LEAST32_MIN = "__INT_LEAST32_MIN"
const INT_LEAST64_MAX = "__INT_LEAST64_MAX"
const INT_LEAST64_MIN = "__INT_LEAST64_MIN"
const INT_LEAST8_MAX = "__INT_LEAST8_MAX"
const INT_LEAST8_MIN = "__INT_LEAST8_MIN"
const LANGUAGE_VERSION = 13
const LARGE_STATE_COUNT = 2
const MAX_ALIAS_SEQUENCE_LENGTH = 4
const MB_LEN_MAX = 1
const MINGW_HAS_DDK_H = 1
const MINGW_HAS_SECURE_API = 1
const PRODUCTION_ID_COUNT = 3
const PTRDIFF_MAX = "__PTRDIFF_MAX__"
const RAND_MAX = 0x7fff
const SIZE_MAX = "__SIZE_MAX__"
const STATE_COUNT = 160
const SYMBOL_COUNT = 85
const TOKEN_COUNT = 54
const TREE_SITTER_SERIALIZATION_BUFFER_SIZE = 1024
const UINTMAX_MAX = "__UINTMAX_MAX__"
const UINTPTR_MAX = "__UINTPTR_MAX__"
const UINT_FAST16_MAX = "__UINT_LEAST16_MAX"
const UINT_FAST32_MAX = "__UINT_LEAST32_MAX"
const UINT_FAST64_MAX = "__UINT_LEAST64_MAX"
const UINT_FAST8_MAX = "__UINT_LEAST8_MAX"
const UINT_LEAST16_MAX = "__UINT_LEAST16_MAX"
const UINT_LEAST32_MAX = "__UINT_LEAST32_MAX"
const UINT_LEAST64_MAX = "__UINT_LEAST64_MAX"
const UINT_LEAST8_MAX = "__UINT_LEAST8_MAX"
const USE___UUIDOF = 0
const WCHAR_MAX = "__WCHAR_MAX__"
const WIN32 = 1
const WIN64 = 1
const WINNT = 1
const _ALLOCA_S_HEAP_MARKER = 56797
const _ALLOCA_S_MARKER_SIZE = 16
const _ALLOCA_S_STACK_MARKER = 0xCCCC
const _ALLOCA_S_THRESHOLD = 1024
const _ANONYMOUS_STRUCT = "__MINGW_EXTENSION"
const _ANONYMOUS_UNION = "__MINGW_EXTENSION"
const _ARGMAX = 100
const _ARM64_ = 1
const _CALL_REPORTFAULT = 0x2
const _CRTIMP2 = "_CRTIMP"
const _CRTIMP_ALTERNATIVE = "_CRTIMP"
const _CRTIMP_NOIA64 = "_CRTIMP"
const _CRTIMP_PURE = "_CRTIMP"
const _EMMINTRIN_H_INCLUDED = 1
const _FREEENTRY = 0
const _HEAP_MAXREQ = 0xFFFFFFFFFFFFFFE0
const _IMMINTRIN_H_INCLUDED = 1
const _MAX_DIR = 256
const _MAX_DRIVE = 3
const _MAX_ENV = 32767
const _MAX_EXT = 256
const _MAX_FNAME = 256
const _MAX_PATH = 260
const _MAX_WAIT_MALLOC_CRT = 60000
const _MCRTIMP = "_CRTIMP"
const _MM3DNOW_H_INCLUDED = 1
const _MMINTRIN_H_INCLUDED = 1
const _MRTIMP2 = "_CRTIMP"
const _M_ARM64 = 1
const _OUT_TO_DEFAULT = 0
const _OUT_TO_MSGBOX = 2
const _OUT_TO_STDERR = 1
const _PMMINTRIN_H_INCLUDED = 1
const _REPORT_ERRMODE = 3
const _SECURECRT_FILL_BUFFER_PATTERN = 0xFD
const _USEDENTRY = 1
const _WIN32 = 1
const _WIN32_WINNT = 0x601
const _WIN64 = 1
const _WRITE_ABORT_MSG = 0x1
const _X86GPRINTRIN_H_INCLUDED = 1
const _X86INTRIN_H_INCLUDED = 1
const _XMMINTRIN_H_INCLUDED = 1
const __AARCH64EL__ = 1
const __AARCH64_CMODEL_SMALL__ = 1
const __ARM_64BIT_STATE = 1
const __ARM_ACLE = 202420
const __ARM_ALIGN_MAX_STACK_PWR = 4
const __ARM_ARCH = 8
const __ARM_ARCH_ISA_A64 = 1
const __ARM_ARCH_PROFILE = 'A'
const __ARM_FEATURE_CLZ = 1
const __ARM_FEATURE_DIRECTED_ROUNDING = 1
const __ARM_FEATURE_DIV = 1
const __ARM_FEATURE_FMA = 1
const __ARM_FEATURE_IDIV = 1
const __ARM_FEATURE_LDREX = 0xF
const __ARM_FEATURE_NUMERIC_MAXMIN = 1
const __ARM_FEATURE_UNALIGNED = 1
const __ARM_FP = 0xE
const __ARM_FP16_ARGS = 1
const __ARM_FP16_FORMAT_IEEE = 1
const __ARM_NEON = 1
const __ARM_NEON_FP = 0xE
const __ARM_NEON_SVE_BRIDGE = 1
const __ARM_PCS_AAPCS64 = 1
const __ARM_SIZEOF_MINIMAL_ENUM = 4
const __ARM_SIZEOF_WCHAR_T = 4
const __ARM_STATE_ZA = 1
const __ARM_STATE_ZT0 = 1
const __ATOMIC_ACQUIRE = 2
const __ATOMIC_ACQ_REL = 4
const __ATOMIC_CONSUME = 1
const __ATOMIC_RELAXED = 0
const __ATOMIC_RELEASE = 3
const __ATOMIC_SEQ_CST = 5
const __BIGGEST_ALIGNMENT__ = 16
const __BITINT_MAXWIDTH__ = 128
const __BOOL_WIDTH__ = 1
const __BYTE_ORDER__ = "__ORDER_LITTLE_ENDIAN__"
const __C89_NAMELESS = "__MINGW_EXTENSION"
const __CCGO__ = 1
const __CHAR_BIT__ = 8
const __CLANG_ATOMIC_BOOL_LOCK_FREE = 2
const __CLANG_ATOMIC_CHAR16_T_LOCK_FREE = 2
const __CLANG_ATOMIC_CHAR32_T_LOCK_FREE = 2
const __CLANG_ATOMIC_CHAR_LOCK_FREE = 2
const __CLANG_ATOMIC_INT_LOCK_FREE = 2
const __CLANG_ATOMIC_LLONG_LOCK_FREE = 2
const __CLANG_ATOMIC_LONG_LOCK_FREE = 2
const __CLANG_ATOMIC_POINTER_LOCK_FREE = 2
const __CLANG_ATOMIC_SHORT_LOCK_FREE = 2
const __CLANG_ATOMIC_WCHAR_T_LOCK_FREE = 2
const __CONSTANT_CFSTRINGS__ = 1
const __CRTDECL = "__cdecl"
const __DBL_DECIMAL_DIG__ = 17
const __DBL_DENORM_MIN__ = 4.9406564584124654e-324
const __DBL_DIG__ = 15
const __DBL_EPSILON__ = 2.2204460492503131e-16
const __DBL_HAS_DENORM__ = 1
const __DBL_HAS_INFINITY__ = 1
const __DBL_HAS_QUIET_NAN__ = 1
const __DBL_MANT_DIG__ = 53
const __DBL_MAX_10_EXP__ = 308
const __DBL_MAX_EXP__ = 1024
const __DBL_MAX__ = 1.7976931348623157e+308
const __DBL_MIN__ = 2.2250738585072014e-308
const __DBL_NORM_MAX__ = 1.7976931348623157e+308
const __DECIMAL_DIG__ = "__LDBL_DECIMAL_DIG__"
const __FINITE_MATH_ONLY__ = 0
const __FLT16_DECIMAL_DIG__ = 5
const __FLT16_DENORM_MIN__ = 5.9604644775390625e-8
const __FLT16_DIG__ = 3
const __FLT16_EPSILON__ = 9.765625e-4
const __FLT16_HAS_DENORM__ = 1
const __FLT16_HAS_INFINITY__ = 1
const __FLT16_HAS_QUIET_NAN__ = 1
const __FLT16_MANT_DIG__ = 11
const __FLT16_MAX_10_EXP__ = 4
const __FLT16_MAX_EXP__ = 16
const __FLT16_MAX__ = 6.5504e+4
const __FLT16_MIN__ = 6.103515625e-5
const __FLT16_NORM_MAX__ = 6.5504e+4
const __FLT_DECIMAL_DIG__ = 9
const __FLT_DENORM_MIN__ = 1.40129846e-45
const __FLT_DIG__ = 6
const __FLT_EPSILON__ = 1.19209290e-7
const __FLT_HAS_DENORM__ = 1
const __FLT_HAS_INFINITY__ = 1
const __FLT_HAS_QUIET_NAN__ = 1
const __FLT_MANT_DIG__ = 24
const __FLT_MAX_10_EXP__ = 38
const __FLT_MAX_EXP__ = 128
const __FLT_MAX__ = 3.40282347e+38
const __FLT_MIN__ = 1.17549435e-38
const __FLT_NORM_MAX__ = 3.40282347e+38
const __FLT_RADIX__ = 2
const __FPCLASS_NEGINF = 0x0004
const __FPCLASS_NEGNORMAL = 0x0008
const __FPCLASS_NEGSUBNORMAL = 0x0010
const __FPCLASS_NEGZERO = 0x0020
const __FPCLASS_POSINF = 0x0200
const __FPCLASS_POSNORMAL = 0x0100
const __FPCLASS_POSSUBNORMAL = 0x0080
const __FPCLASS_POSZERO = 0x0040
const __FPCLASS_QNAN = 0x0002
const __FPCLASS_SNAN = 0x0001
const __FP_FAST_FMA = 1
const __FP_FAST_FMAF = 1
const __FUNCTION_MULTI_VERSIONING_SUPPORT_LEVEL = 202430
const __FUNCTION__ = "__func__"
const __GCC_ASM_FLAG_OUTPUTS__ = 1
const __GCC_ATOMIC_BOOL_LOCK_FREE = 2
const __GCC_ATOMIC_CHAR16_T_LOCK_FREE = 2
const __GCC_ATOMIC_CHAR32_T_LOCK_FREE = 2
const __GCC_ATOMIC_CHAR_LOCK_FREE = 2
const __GCC_ATOMIC_INT_LOCK_FREE = 2
const __GCC_ATOMIC_LLONG_LOCK_FREE = 2
const __GCC_ATOMIC_LONG_LOCK_FREE = 2
const __GCC_ATOMIC_POINTER_LOCK_FREE = 2
const __GCC_ATOMIC_SHORT_LOCK_FREE = 2
const __GCC_ATOMIC_TEST_AND_SET_TRUEVAL = 1
const __GCC_ATOMIC_WCHAR_T_LOCK_FREE = 2
const __GCC_CONSTRUCTIVE_SIZE = 64
const __GCC_DESTRUCTIVE_SIZE = 256
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_1 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_16 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_2 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_4 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_8 = 1
const __GNUC_MINOR__ = 2
const __GNUC_PATCHLEVEL__ = 1
const __GNUC_STDC_INLINE__ = 1
const __GNUC__ = 4
const __GNU_EXTENSION = "__MINGW_EXTENSION"
const __GOT_SECURE_LIB__ = "__STDC_SECURE_LIB__"
const __GXX_ABI_VERSION = 1002
const __GXX_TYPEINFO_EQUALITY_INLINE = 0
const __HAVE_FUNCTION_MULTI_VERSIONING = 1
const __INT16_FMTd__ = "hd"
const __INT16_FMTi__ = "hi"
const __INT16_MAX__ = 32767
const __INT16_TYPE__ = "short"
const __INT32_FMTd__ = "d"
const __INT32_FMTi__ = "i"
const __INT32_MAX__ = 2147483647
const __INT32_TYPE__ = "int"
const __INT64_C_SUFFIX__ = "LL"
const __INT64_FMTd__ = "lld"
const __INT64_FMTi__ = "lli"
const __INT64_MAX__ = 9223372036854775807
const __INT8_FMTd__ = "hhd"
const __INT8_FMTi__ = "hhi"
const __INT8_MAX__ = 127
const __INTMAX_C_SUFFIX__ = "LL"
const __INTMAX_FMTd__ = "lld"
const __INTMAX_FMTi__ = "lli"
const __INTMAX_MAX__ = 9223372036854775807
const __INTMAX_WIDTH__ = 64
const __INTPTR_FMTd__ = "lld"
const __INTPTR_FMTi__ = "lli"
const __INTPTR_MAX__ = 9223372036854775807
const __INTPTR_WIDTH__ = 64
const __INT_FAST16_FMTd__ = "hd"
const __INT_FAST16_FMTi__ = "hi"
const __INT_FAST16_MAX__ = 32767
const __INT_FAST16_TYPE__ = "short"
const __INT_FAST16_WIDTH__ = 16
const __INT_FAST32_FMTd__ = "d"
const __INT_FAST32_FMTi__ = "i"
const __INT_FAST32_MAX__ = 2147483647
const __INT_FAST32_TYPE__ = "int"
const __INT_FAST32_WIDTH__ = 32
const __INT_FAST64_FMTd__ = "lld"
const __INT_FAST64_FMTi__ = "lli"
const __INT_FAST64_MAX__ = 9223372036854775807
const __INT_FAST64_WIDTH__ = 64
const __INT_FAST8_FMTd__ = "hhd"
const __INT_FAST8_FMTi__ = "hhi"
const __INT_FAST8_MAX__ = 127
const __INT_FAST8_WIDTH__ = 8
const __INT_LEAST16_FMTd__ = "hd"
const __INT_LEAST16_FMTi__ = "hi"
const __INT_LEAST16_MAX__ = 32767
const __INT_LEAST16_TYPE__ = "short"
const __INT_LEAST16_WIDTH__ = 16
const __INT_LEAST32_FMTd__ = "d"
const __INT_LEAST32_FMTi__ = "i"
const __INT_LEAST32_MAX__ = 2147483647
const __INT_LEAST32_TYPE__ = "int"
const __INT_LEAST32_WIDTH__ = 32
const __INT_LEAST64_FMTd__ = "lld"
const __INT_LEAST64_FMTi__ = "lli"
const __INT_LEAST64_MAX = "INT64_MAX"
const __INT_LEAST64_MAX__ = 9223372036854775807
const __INT_LEAST64_MIN = "INT64_MIN"
const __INT_LEAST64_WIDTH__ = 64
const __INT_LEAST8_FMTd__ = "hhd"
const __INT_LEAST8_FMTi__ = "hhi"
const __INT_LEAST8_MAX__ = 127
const __INT_LEAST8_WIDTH__ = 8
const __INT_MAX__ = 2147483647
const __INT_WIDTH__ = 32
const __LDBL_DECIMAL_DIG__ = 17
const __LDBL_DENORM_MIN__ = 4.9406564584124654e-324
const __LDBL_DIG__ = 15
const __LDBL_EPSILON__ = 2.2204460492503131e-16
const __LDBL_HAS_DENORM__ = 1
const __LDBL_HAS_INFINITY__ = 1
const __LDBL_HAS_QUIET_NAN__ = 1
const __LDBL_MANT_DIG__ = 53
const __LDBL_MAX_10_EXP__ = 308
const __LDBL_MAX_EXP__ = 1024
const __LDBL_MAX__ = 1.7976931348623157e+308
const __LDBL_MIN__ = 2.2250738585072014e-308
const __LDBL_NORM_MAX__ = 1.7976931348623157e+308
const __LITTLE_ENDIAN__ = 1
const __LLONG_WIDTH__ = 64
const __LONG32 = "long"
const __LONG_LONG_MAX__ = 9223372036854775807
const __LONG_MAX__ = 2147483647
const __LONG_WIDTH__ = 32
const __MEMORY_SCOPE_DEVICE = 1
const __MEMORY_SCOPE_SINGLE = 4
const __MEMORY_SCOPE_SYSTEM = 0
const __MEMORY_SCOPE_WRKGRP = 2
const __MEMORY_SCOPE_WVFRNT = 3
const __MINGW32_MAJOR_VERSION = 3
const __MINGW32_MINOR_VERSION = 11
const __MINGW32__ = 1
const __MINGW64_VERSION_BUGFIX = 0
const __MINGW64_VERSION_MAJOR = 14
const __MINGW64_VERSION_MINOR = 0
const __MINGW64_VERSION_RC = 0
const __MINGW64_VERSION_STATE = "alpha"
const __MINGW64__ = 1
const __MINGW_DEBUGBREAK_IMPL = 1
const __MINGW_FASTFAIL_IMPL = 1
const __MINGW_FORTIFY_LEVEL = 0
const __MINGW_FORTIFY_VA_ARG = 0
const __MINGW_HAVE_ANSI_C99_PRINTF = 1
const __MINGW_HAVE_ANSI_C99_SCANF = 1
const __MINGW_HAVE_WIDE_C99_PRINTF = 1
const __MINGW_HAVE_WIDE_C99_SCANF = 1
const __MINGW_MSVC2005_DEPREC_STR = "This POSIX function is deprecated beginning in Visual C++ 2005, use _CRT_NONSTDC_NO_DEPRECATE to disable deprecation"
const __MINGW_PREFETCH_IMPL = 1
const __MINGW_SEC_WARN_STR = "This function or variable may be unsafe, use _CRT_SECURE_NO_WARNINGS to disable deprecation"
const __MINGW_USE_UNDERSCORE_PREFIX = 0
const __MSVCRT_VERSION__ = 0xE00
const __MSVCRT__ = 1
const __NO_INLINE__ = 1
const __OBJC_BOOL_IS_BOOL = 0
const __OPENCL_MEMORY_SCOPE_ALL_SVM_DEVICES = 3
const __OPENCL_MEMORY_SCOPE_DEVICE = 2
const __OPENCL_MEMORY_SCOPE_SUB_GROUP = 4
const __OPENCL_MEMORY_SCOPE_WORK_GROUP = 1
const __OPENCL_MEMORY_SCOPE_WORK_ITEM = 0
const __ORDER_BIG_ENDIAN__ = 4321
const __ORDER_LITTLE_ENDIAN__ = 1234
const __ORDER_PDP_ENDIAN__ = 3412
const __PIC__ = 2
const __POINTER_WIDTH__ = 64
const __PRAGMA_REDEFINE_EXTNAME = 1
const __PRETTY_FUNCTION__ = "__func__"
const __PTRDIFF_FMTd__ = "lld"
const __PTRDIFF_FMTi__ = "lli"
const __PTRDIFF_MAX__ = 9223372036854775807
const __PTRDIFF_WIDTH__ = 64
const __SCHAR_MAX__ = 127
const __SEH__ = 1
const __SHRT_MAX__ = 32767
const __SHRT_WIDTH__ = 16
const __SIG_ATOMIC_MAX__ = 2147483647
const __SIG_ATOMIC_WIDTH__ = 32
const __SIZEOF_DOUBLE__ = 8
const __SIZEOF_FLOAT__ = 4
const __SIZEOF_INT128__ = 16
const __SIZEOF_INT__ = 4
const __SIZEOF_LONG_DOUBLE__ = 8
const __SIZEOF_LONG_LONG__ = 8
const __SIZEOF_LONG__ = 4
const __SIZEOF_POINTER__ = 8
const __SIZEOF_PTRDIFF_T__ = 8
const __SIZEOF_SHORT__ = 2
const __SIZEOF_SIZE_T__ = 8
const __SIZEOF_WCHAR_T__ = 2
const __SIZEOF_WINT_T__ = 2
const __SIZE_FMTX__ = "llX"
const __SIZE_FMTo__ = "llo"
const __SIZE_FMTu__ = "llu"
const __SIZE_FMTx__ = "llx"
const __SIZE_MAX__ = "18446744073709551615U"
const __SIZE_WIDTH__ = 64
const __STDC_EMBED_EMPTY__ = 2
const __STDC_EMBED_FOUND__ = 1
const __STDC_EMBED_NOT_FOUND__ = 0
const __STDC_HOSTED__ = 1
const __STDC_SECURE_LIB__ = 200411
const __STDC_UTF_16__ = 1
const __STDC_UTF_32__ = 1
const __STDC_VERSION__ = 201112
const __STDC__ = 1
const __UINT16_FMTX__ = "hX"
const __UINT16_FMTo__ = "ho"
const __UINT16_FMTu__ = "hu"
const __UINT16_FMTx__ = "hx"
const __UINT16_MAX__ = 65535
const __UINT32_C_SUFFIX__ = "U"
const __UINT32_FMTX__ = "X"
const __UINT32_FMTo__ = "o"
const __UINT32_FMTu__ = "u"
const __UINT32_FMTx__ = "x"
const __UINT32_MAX__ = 4294967295
const __UINT64_C_SUFFIX__ = "ULL"
const __UINT64_FMTX__ = "llX"
const __UINT64_FMTo__ = "llo"
const __UINT64_FMTu__ = "llu"
const __UINT64_FMTx__ = "llx"
const __UINT64_MAX__ = "18446744073709551615U"
const __UINT8_FMTX__ = "hhX"
const __UINT8_FMTo__ = "hho"
const __UINT8_FMTu__ = "hhu"
const __UINT8_FMTx__ = "hhx"
const __UINT8_MAX__ = 255
const __UINTMAX_C_SUFFIX__ = "ULL"
const __UINTMAX_FMTX__ = "llX"
const __UINTMAX_FMTo__ = "llo"
const __UINTMAX_FMTu__ = "llu"
const __UINTMAX_FMTx__ = "llx"
const __UINTMAX_MAX__ = "18446744073709551615U"
const __UINTMAX_WIDTH__ = 64
const __UINTPTR_FMTX__ = "llX"
const __UINTPTR_FMTo__ = "llo"
const __UINTPTR_FMTu__ = "llu"
const __UINTPTR_FMTx__ = "llx"
const __UINTPTR_MAX__ = "18446744073709551615U"
const __UINTPTR_WIDTH__ = 64
const __UINT_FAST16_FMTX__ = "hX"
const __UINT_FAST16_FMTo__ = "ho"
const __UINT_FAST16_FMTu__ = "hu"
const __UINT_FAST16_FMTx__ = "hx"
const __UINT_FAST16_MAX__ = 65535
const __UINT_FAST32_FMTX__ = "X"
const __UINT_FAST32_FMTo__ = "o"
const __UINT_FAST32_FMTu__ = "u"
const __UINT_FAST32_FMTx__ = "x"
const __UINT_FAST32_MAX__ = 4294967295
const __UINT_FAST64_FMTX__ = "llX"
const __UINT_FAST64_FMTo__ = "llo"
const __UINT_FAST64_FMTu__ = "llu"
const __UINT_FAST64_FMTx__ = "llx"
const __UINT_FAST64_MAX__ = "18446744073709551615U"
const __UINT_FAST8_FMTX__ = "hhX"
const __UINT_FAST8_FMTo__ = "hho"
const __UINT_FAST8_FMTu__ = "hhu"
const __UINT_FAST8_FMTx__ = "hhx"
const __UINT_FAST8_MAX__ = 255
const __UINT_LEAST16_FMTX__ = "hX"
const __UINT_LEAST16_FMTo__ = "ho"
const __UINT_LEAST16_FMTu__ = "hu"
const __UINT_LEAST16_FMTx__ = "hx"
const __UINT_LEAST16_MAX__ = 65535
const __UINT_LEAST32_FMTX__ = "X"
const __UINT_LEAST32_FMTo__ = "o"
const __UINT_LEAST32_FMTu__ = "u"
const __UINT_LEAST32_FMTx__ = "x"
const __UINT_LEAST32_MAX__ = 4294967295
const __UINT_LEAST64_FMTX__ = "llX"
const __UINT_LEAST64_FMTo__ = "llo"
const __UINT_LEAST64_FMTu__ = "llu"
const __UINT_LEAST64_FMTx__ = "llx"
const __UINT_LEAST64_MAX = "UINT64_MAX"
const __UINT_LEAST64_MAX__ = "18446744073709551615U"
const __UINT_LEAST8_FMTX__ = "hhX"
const __UINT_LEAST8_FMTo__ = "hho"
const __UINT_LEAST8_FMTu__ = "hhu"
const __UINT_LEAST8_FMTx__ = "hhx"
const __UINT_LEAST8_MAX__ = 255
const __USE_MINGW_ANSI_STDIO = 0
const __VERSION__ = "Clang 21.1.8 (https://github.com/llvm/llvm-project.git 2078da43e25a4623cab2d0d60decddf709aaea28)"
const __WCHAR_MAX__ = 65535
const __WCHAR_UNSIGNED__ = 1
const __WCHAR_WIDTH__ = 16
const __WIN32 = 1
const __WIN32__ = 1
const __WIN64 = 1
const __WIN64__ = 1
const __WINNT = 1
const __WINNT__ = 1
const __WINT_MAX__ = 65535
const __WINT_UNSIGNED__ = 1
const __WINT_WIDTH__ = 16
const __aarch64__ = 1
const __bool_true_false_are_defined = 1
const __clang__ = 1
const __clang_literal_encoding__ = "UTF-8"
const __clang_major__ = 21
const __clang_minor__ = 1
const __clang_patchlevel__ = 8
const __clang_version__ = "21.1.8 (https://github.com/llvm/llvm-project.git 2078da43e25a4623cab2d0d60decddf709aaea28)"
const __clang_wide_literal_encoding__ = "UTF-16"
const __int16 = "short"
const __int32 = "int"
const __int8 = "char"
const __llvm__ = 1
const __mingw_bos_ovr = "__mingw_ovr"
const __pic__ = 2
const _inline = "__inline"
const bool1 = "_Bool"
const chan1 = "chan_token"
const defer1 = "defer_token"
const environ1 = "_environ"
const fallthrough1 = "fallthrough_token"
const false1 = 0
const func1 = "func_token"
const go1 = "go_token"
const import1 = "import_token"
const interface1 = "interface_token"
const map1 = "map_token"
const onexit_t = "_onexit_t"
const package1 = "package_token"
const range1 = "range_token"
const select2 = "select_token"
const sys_errlist = "_sys_errlist"
const sys_nerr = "_sys_nerr"
const true1 = 1
const ts_builtin_sym_end = 0
const type1 = "type_token"
const var1 = "var_token"

type __builtin_va_list = uintptr

type __predefined_size_t = uint64

type __predefined_wchar_t = uint16

type __predefined_ptrdiff_t = int64

type int64_t = int64

type uint64_t = uint64

type int_least64_t = int64

type uint_least64_t = uint64

type int_fast64_t = int64

type uint_fast64_t = uint64

type int32_t = int32

type uint32_t = uint32

type int_least32_t = int32

type uint_least32_t = uint32

type int_fast32_t = int32

type uint_fast32_t = uint32

type int16_t = int16

type uint16_t = uint16

type int_least16_t = int16

type uint_least16_t = uint16

type int_fast16_t = int16

type uint_fast16_t = uint16

type int8_t = int8

type uint8_t = uint8

type int_least8_t = int8

type uint_least8_t = uint8

type int_fast8_t = int8

type uint_fast8_t = uint8

type intptr_t = int64

type uintptr_t = uint64

type intmax_t = int64

type uintmax_t = uint64

type __gnuc_va_list = uintptr

type va_list = uintptr

type size_t = uint64

type ssize_t = int64

type rsize_t = uint64

type ptrdiff_t = int64

type wchar_t = uint16

type wint_t = uint16

type wctype_t = uint16

type errno_t = int32

type __time32_t = int32

type __time64_t = int64

type time_t = int64

type threadlocaleinfostruct = struct {
	F_locale_pctype      uintptr
	F_locale_mb_cur_max  int32
	F_locale_lc_codepage uint32
}

type pthreadlocinfo = uintptr

type pthreadmbcinfo = uintptr

type _locale_tstruct = struct {
	Flocinfo pthreadlocinfo
	Fmbcinfo pthreadmbcinfo
}

type localeinfo_struct = _locale_tstruct

type _locale_t = uintptr

type LC_ID = struct {
	FwLanguage uint16
	FwCountry  uint16
	FwCodePage uint16
}

type tagLC_ID = LC_ID

type LPLC_ID = uintptr

type threadlocinfo = struct {
	F_locale_pctype      uintptr
	F_locale_mb_cur_max  int32
	F_locale_lc_codepage uint32
}

type _onexit_t = uintptr

type div_t = struct {
	Fquot int32
	Frem  int32
}

type _div_t = div_t

type ldiv_t = struct {
	Fquot int32
	Frem  int32
}

type _ldiv_t = ldiv_t

type _LDOUBLE = struct {
	Fld [10]uint8
}

type _CRT_DOUBLE = struct {
	Fx float64
}

type _CRT_FLOAT = struct {
	Ff float32
}

type _LONGDOUBLE = struct {
	Fx float64
}

type _LDBL12 = struct {
	Fld12 [12]uint8
}

type _purecall_handler = uintptr

type _invalid_parameter_handler = uintptr

type lldiv_t = struct {
	Fquot int64
	Frem  int64
}

type _HEAPINFO = struct {
	F_pentry  uintptr
	F_size    size_t
	F_useflag int32
}

type _heapinfo = _HEAPINFO

type TSStateId = uint16

type TSSymbol = uint16

type TSFieldId = uint16

type TSLanguage = struct {
	Fversion                   uint32_t
	Fsymbol_count              uint32_t
	Falias_count               uint32_t
	Ftoken_count               uint32_t
	Fexternal_token_count      uint32_t
	Fstate_count               uint32_t
	Flarge_state_count         uint32_t
	Fproduction_id_count       uint32_t
	Ffield_count               uint32_t
	Fmax_alias_sequence_length uint16_t
	Fparse_table               uintptr
	Fsmall_parse_table         uintptr
	Fsmall_parse_table_map     uintptr
	Fparse_actions             uintptr
	Fsymbol_names              uintptr
	Ffield_names               uintptr
	Ffield_map_slices          uintptr
	Ffield_map_entries         uintptr
	Fsymbol_metadata           uintptr
	Fpublic_symbol_map         uintptr
	Falias_map                 uintptr
	Falias_sequences           uintptr
	Flex_modes                 uintptr
	Flex_fn                    uintptr
	Fkeyword_lex_fn            uintptr
	Fkeyword_capture_token     TSSymbol
	Fexternal_scanner          struct {
		Fstates      uintptr
		Fsymbol_map  uintptr
		Fcreate      uintptr
		Fdestroy     uintptr
		Fscan        uintptr
		Fserialize   uintptr
		Fdeserialize uintptr
	}
}

type TSFieldMapEntry = struct {
	Ffield_id    TSFieldId
	Fchild_index uint8_t
	Finherited   uint8
}

type TSFieldMapSlice = struct {
	Findex  uint16_t
	Flength uint16_t
}

type TSSymbolMetadata = struct {
	Fvisible   uint8
	Fnamed     uint8
	Fsupertype uint8
}

type TSLexer = struct {
	Flookahead                  int32_t
	Fresult_symbol              TSSymbol
	Fadvance                    uintptr
	Fmark_end                   uintptr
	Fget_column                 uintptr
	Fis_at_included_range_start uintptr
	Feof                        uintptr
}

type TSParseActionType = int32

const TSParseActionTypeShift = 0
const TSParseActionTypeReduce = 1
const TSParseActionTypeAccept = 2
const TSParseActionTypeRecover = 3

type TSParseAction = struct {
	Freduce [0]struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}
	Ftype_token [0]uint8_t
	Fshift      struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}
	F__ccgo_pad3 [2]byte
}

type TSLexMode = struct {
	Flex_state          uint16_t
	Fexternal_lex_state uint16_t
}

type TSParseActionEntry = struct {
	Fentry [0]struct {
		Fcount    uint8_t
		Freusable uint8
	}
	Faction TSParseAction
}

const anon_sym_LT = 1
const anon_sym_POUNDMarkdown = 2
const anon_sym_GT = 3
const anon_sym_LT_SLASH = 4
const anon_sym_SLASH_GT = 5
const anon_sym_LBRACE = 6
const anon_sym_EQ = 7
const anon_sym_DOT_DOT_DOT = 8
const anon_sym_CARET = 9
const anon_sym_RBRACE = 10
const aux_sym_expression_value_token1 = 11
const anon_sym_LBRACE_RBRACE = 12
const anon_sym_LT_BANG_DASH_DASH = 13
const aux_sym__public_comment_token1 = 14
const anon_sym_DASH_DASH_GT = 15
const anon_sym_LBRACE_BANG_DASH_DASH = 16
const anon_sym_DASH_DASH_RBRACE = 17
const anon_sym_LBRACE_POUND = 18
const anon_sym_if = 19
const anon_sym_unless = 20
const anon_sym_for = 21
const anon_sym_case = 22
const anon_sym_LBRACE_SLASH = 23
const anon_sym_else = 24
const anon_sym_elseif = 25
const anon_sym_match = 26
const anon_sym_COLON = 27
const anon_sym_SQUOTE = 28
const aux_sym_quoted_attribute_value_token1 = 29
const anon_sym_DQUOTE = 30
const aux_sym_quoted_attribute_value_token2 = 31
const sym_attribute_value = 32
const sym_tag_name = 33
const sym_component_name = 34
const sym_attribute_name = 35
const anon_sym_show = 36
const anon_sym_let = 37
const anon_sym_args = 38
const anon_sym_values = 39
const anon_sym_hook = 40
const anon_sym_on_DASHclick = 41
const anon_sym_on_DASHcapture_DASHclick = 42
const anon_sym_on_DASHblur = 43
const anon_sym_on_DASHfocus = 44
const anon_sym_on_DASHchange = 45
const anon_sym_on_DASHsubmit = 46
const anon_sym_on_DASHkeydown = 47
const anon_sym_on_DASHkeyup = 48
const anon_sym_on_DASHwindow_DASHfocus = 49
const anon_sym_on_DASHwindow_DASHblur = 50
const anon_sym_on_DASHwindow_DASHkeydown = 51
const anon_sym_on_DASHwindow_DASHkeyup = 52
const sym_text = 53
const sym_fragment = 54
const sym__node = 55
const sym_tag = 56
const sym_component = 57
const sym_block = 58
const sym_start_markdown = 59
const sym_end_markdown = 60
const sym_start_tag = 61
const sym_end_tag = 62
const sym_self_closing_tag = 63
const sym_start_component = 64
const sym_end_component = 65
const sym_self_closing_component = 66
const sym_expression = 67
const sym_expression_value = 68
const sym_comment = 69
const sym__public_comment = 70
const sym__private_comment = 71
const sym_start_block = 72
const sym_block_name = 73
const sym_end_block = 74
const sym_subblock = 75
const sym_subblock_name = 76
const sym_attribute = 77
const sym_directive = 78
const sym_quoted_attribute_value = 79
const sym_directive_name = 80
const aux_sym_fragment_repeat1 = 81
const aux_sym_block_repeat1 = 82
const aux_sym_start_markdown_repeat1 = 83
const aux_sym__public_comment_repeat1 = 84
const anon_alias_sym_comment = 85
const anon_alias_sym_expression_value = 86

var ts_symbol_names = [87]uintptr{
	0:  __ccgo_ts,
	1:  __ccgo_ts + 4,
	2:  __ccgo_ts + 6,
	3:  __ccgo_ts + 21,
	4:  __ccgo_ts + 23,
	5:  __ccgo_ts + 26,
	6:  __ccgo_ts + 29,
	7:  __ccgo_ts + 31,
	8:  __ccgo_ts + 33,
	9:  __ccgo_ts + 37,
	10: __ccgo_ts + 39,
	11: __ccgo_ts + 41,
	12: __ccgo_ts + 65,
	13: __ccgo_ts + 68,
	14: __ccgo_ts + 73,
	15: __ccgo_ts + 96,
	16: __ccgo_ts + 100,
	17: __ccgo_ts + 105,
	18: __ccgo_ts + 109,
	19: __ccgo_ts + 112,
	20: __ccgo_ts + 115,
	21: __ccgo_ts + 122,
	22: __ccgo_ts + 126,
	23: __ccgo_ts + 131,
	24: __ccgo_ts + 134,
	25: __ccgo_ts + 139,
	26: __ccgo_ts + 146,
	27: __ccgo_ts + 152,
	28: __ccgo_ts + 154,
	29: __ccgo_ts + 156,
	30: __ccgo_ts + 172,
	31: __ccgo_ts + 156,
	32: __ccgo_ts + 156,
	33: __ccgo_ts + 174,
	34: __ccgo_ts + 6,
	35: __ccgo_ts + 183,
	36: __ccgo_ts + 198,
	37: __ccgo_ts + 203,
	38: __ccgo_ts + 207,
	39: __ccgo_ts + 212,
	40: __ccgo_ts + 219,
	41: __ccgo_ts + 224,
	42: __ccgo_ts + 233,
	43: __ccgo_ts + 250,
	44: __ccgo_ts + 258,
	45: __ccgo_ts + 267,
	46: __ccgo_ts + 277,
	47: __ccgo_ts + 287,
	48: __ccgo_ts + 298,
	49: __ccgo_ts + 307,
	50: __ccgo_ts + 323,
	51: __ccgo_ts + 338,
	52: __ccgo_ts + 356,
	53: __ccgo_ts + 372,
	54: __ccgo_ts + 377,
	55: __ccgo_ts + 386,
	56: __ccgo_ts + 392,
	57: __ccgo_ts + 396,
	58: __ccgo_ts + 406,
	59: __ccgo_ts + 412,
	60: __ccgo_ts + 427,
	61: __ccgo_ts + 440,
	62: __ccgo_ts + 450,
	63: __ccgo_ts + 458,
	64: __ccgo_ts + 475,
	65: __ccgo_ts + 491,
	66: __ccgo_ts + 505,
	67: __ccgo_ts + 528,
	68: __ccgo_ts + 539,
	69: __ccgo_ts + 556,
	70: __ccgo_ts + 564,
	71: __ccgo_ts + 580,
	72: __ccgo_ts + 597,
	73: __ccgo_ts + 609,
	74: __ccgo_ts + 620,
	75: __ccgo_ts + 630,
	76: __ccgo_ts + 639,
	77: __ccgo_ts + 653,
	78: __ccgo_ts + 663,
	79: __ccgo_ts + 673,
	80: __ccgo_ts + 696,
	81: __ccgo_ts + 711,
	82: __ccgo_ts + 728,
	83: __ccgo_ts + 742,
	84: __ccgo_ts + 765,
	85: __ccgo_ts + 556,
	86: __ccgo_ts + 539,
}

var ts_symbol_map = [87]TSSymbol{
	1:  uint16(anon_sym_LT),
	2:  uint16(sym_component_name),
	3:  uint16(anon_sym_GT),
	4:  uint16(anon_sym_LT_SLASH),
	5:  uint16(anon_sym_SLASH_GT),
	6:  uint16(anon_sym_LBRACE),
	7:  uint16(anon_sym_EQ),
	8:  uint16(anon_sym_DOT_DOT_DOT),
	9:  uint16(anon_sym_CARET),
	10: uint16(anon_sym_RBRACE),
	11: uint16(aux_sym_expression_value_token1),
	12: uint16(anon_sym_LBRACE_RBRACE),
	13: uint16(anon_sym_LT_BANG_DASH_DASH),
	14: uint16(aux_sym__public_comment_token1),
	15: uint16(anon_sym_DASH_DASH_GT),
	16: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	17: uint16(anon_sym_DASH_DASH_RBRACE),
	18: uint16(anon_sym_LBRACE_POUND),
	19: uint16(anon_sym_if),
	20: uint16(anon_sym_unless),
	21: uint16(anon_sym_for),
	22: uint16(anon_sym_case),
	23: uint16(anon_sym_LBRACE_SLASH),
	24: uint16(anon_sym_else),
	25: uint16(anon_sym_elseif),
	26: uint16(anon_sym_match),
	27: uint16(anon_sym_COLON),
	28: uint16(anon_sym_SQUOTE),
	29: uint16(sym_attribute_value),
	30: uint16(anon_sym_DQUOTE),
	31: uint16(sym_attribute_value),
	32: uint16(sym_attribute_value),
	33: uint16(sym_tag_name),
	34: uint16(sym_component_name),
	35: uint16(sym_attribute_name),
	36: uint16(anon_sym_show),
	37: uint16(anon_sym_let),
	38: uint16(anon_sym_args),
	39: uint16(anon_sym_values),
	40: uint16(anon_sym_hook),
	41: uint16(anon_sym_on_DASHclick),
	42: uint16(anon_sym_on_DASHcapture_DASHclick),
	43: uint16(anon_sym_on_DASHblur),
	44: uint16(anon_sym_on_DASHfocus),
	45: uint16(anon_sym_on_DASHchange),
	46: uint16(anon_sym_on_DASHsubmit),
	47: uint16(anon_sym_on_DASHkeydown),
	48: uint16(anon_sym_on_DASHkeyup),
	49: uint16(anon_sym_on_DASHwindow_DASHfocus),
	50: uint16(anon_sym_on_DASHwindow_DASHblur),
	51: uint16(anon_sym_on_DASHwindow_DASHkeydown),
	52: uint16(anon_sym_on_DASHwindow_DASHkeyup),
	53: uint16(sym_text),
	54: uint16(sym_fragment),
	55: uint16(sym__node),
	56: uint16(sym_tag),
	57: uint16(sym_component),
	58: uint16(sym_block),
	59: uint16(sym_start_markdown),
	60: uint16(sym_end_markdown),
	61: uint16(sym_start_tag),
	62: uint16(sym_end_tag),
	63: uint16(sym_self_closing_tag),
	64: uint16(sym_start_component),
	65: uint16(sym_end_component),
	66: uint16(sym_self_closing_component),
	67: uint16(sym_expression),
	68: uint16(sym_expression_value),
	69: uint16(sym_comment),
	70: uint16(sym__public_comment),
	71: uint16(sym__private_comment),
	72: uint16(sym_start_block),
	73: uint16(sym_block_name),
	74: uint16(sym_end_block),
	75: uint16(sym_subblock),
	76: uint16(sym_subblock_name),
	77: uint16(sym_attribute),
	78: uint16(sym_directive),
	79: uint16(sym_quoted_attribute_value),
	80: uint16(sym_directive_name),
	81: uint16(aux_sym_fragment_repeat1),
	82: uint16(aux_sym_block_repeat1),
	83: uint16(aux_sym_start_markdown_repeat1),
	84: uint16(aux_sym__public_comment_repeat1),
	85: uint16(anon_alias_sym_comment),
	86: uint16(anon_alias_sym_expression_value),
}

var ts_symbol_metadata = [87]TSSymbolMetadata{
	0: {
		Fnamed: libc.BoolUint8(true1 != 0),
	},
	1: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	2: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	3: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	4: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	5: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	6: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	7: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	8: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	9: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	10: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	11: {},
	12: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	13: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	14: {},
	15: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	16: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	17: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	18: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	19: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	20: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	21: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	22: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	23: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	24: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	25: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	26: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	27: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	28: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	29: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	30: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	31: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	32: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	33: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	34: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	35: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	36: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	37: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	38: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	39: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	40: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	41: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	42: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	43: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	44: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	45: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	46: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	47: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	48: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	49: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	50: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	51: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	52: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	53: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	54: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	55: {
		Fnamed: libc.BoolUint8(true1 != 0),
	},
	56: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	57: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	58: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	59: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	60: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	61: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	62: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	63: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	64: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	65: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	66: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	67: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	68: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	69: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	70: {
		Fnamed: libc.BoolUint8(true1 != 0),
	},
	71: {
		Fnamed: libc.BoolUint8(true1 != 0),
	},
	72: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	73: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	74: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	75: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	76: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	77: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	78: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	79: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	80: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	81: {},
	82: {},
	83: {},
	84: {},
	85: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	86: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
}

var ts_alias_sequences = [3][4]TSSymbol{
	0: {},
	1: {
		1: uint16(anon_alias_sym_comment),
	},
	2: {
		1: uint16(anon_alias_sym_expression_value),
	},
}

var ts_non_terminal_alias_map = [17]uint16_t{
	0:  uint16(sym_expression_value),
	1:  uint16(2),
	2:  uint16(sym_expression_value),
	3:  uint16(anon_alias_sym_expression_value),
	4:  uint16(sym__public_comment),
	5:  uint16(2),
	6:  uint16(sym__public_comment),
	7:  uint16(anon_alias_sym_comment),
	8:  uint16(sym__private_comment),
	9:  uint16(2),
	10: uint16(sym__private_comment),
	11: uint16(anon_alias_sym_comment),
	12: uint16(aux_sym__public_comment_repeat1),
	13: uint16(2),
	14: uint16(aux_sym__public_comment_repeat1),
	15: uint16(anon_alias_sym_comment),
}

func sym_attribute_value_character_set_1(tls *libc.TLS, c int32_t) (r uint8) {
	var v1, v2, v3, v4, v5 int32
	var v6 bool
	_, _, _, _, _, _ = v1, v2, v3, v4, v5, v6
	if c < int32('"') {
		if c < int32('\r') {
			if c < int32('\t') {
				v3 = libc.BoolInt32(c == 0)
			} else {
				v3 = libc.BoolInt32(c <= int32('\n'))
			}
			v2 = v3
		} else {
			v2 = libc.BoolInt32(c <= int32('\r') || c == int32(' '))
		}
		v1 = v2
	} else {
		if v6 = c <= int32('"'); !v6 {
			if c < int32('{') {
				if c < int32('<') {
					v5 = libc.BoolInt32(c == int32('\''))
				} else {
					v5 = libc.BoolInt32(c <= int32('>'))
				}
				v4 = v5
			} else {
				v4 = libc.BoolInt32(c <= int32('{') || c == int32('}'))
			}
		}
		v1 = libc.BoolInt32(v6 || v4 != 0)
	}
	return uint8(libc.BoolInt32(v1 != 0))
}

func sym_component_name_character_set_1(tls *libc.TLS, c int32_t) (r uint8) {
	var v1, v2, v3, v4, v6, v7 int32
	var v5, v8 bool
	_, _, _, _, _, _, _, _ = v1, v2, v3, v4, v5, v6, v7, v8
	if c < int32('-') {
		if c < int32('\r') {
			if c < int32('\t') {
				v3 = libc.BoolInt32(c == 0)
			} else {
				v3 = libc.BoolInt32(c <= int32('\n'))
			}
			v2 = v3
		} else {
			if v5 = c <= int32('\r'); !v5 {
				if c < int32('\'') {
					v4 = libc.BoolInt32(c >= int32(' ') && c <= int32('"'))
				} else {
					v4 = libc.BoolInt32(c <= int32('\''))
				}
			}
			v2 = libc.BoolInt32(v5 || v4 != 0)
		}
		v1 = v2
	} else {
		if v8 = c <= int32('-'); !v8 {
			if c < int32('{') {
				if c < int32('<') {
					v7 = libc.BoolInt32(c == int32('/'))
				} else {
					v7 = libc.BoolInt32(c <= int32('>'))
				}
				v6 = v7
			} else {
				v6 = libc.BoolInt32(c <= int32('{') || c == int32('}'))
			}
		}
		v1 = libc.BoolInt32(v8 || v6 != 0)
	}
	return uint8(libc.BoolInt32(v1 != 0))
}

func sym_attribute_name_character_set_1(tls *libc.TLS, c int32_t) (r uint8) {
	var v1, v2, v3, v4, v6, v7, v8 int32
	var v10, v5, v9 bool
	_, _, _, _, _, _, _, _, _, _ = v1, v10, v2, v3, v4, v5, v6, v7, v8, v9
	if c < int32('\'') {
		if c < int32('\r') {
			if c < int32('\t') {
				v3 = libc.BoolInt32(c == 0)
			} else {
				v3 = libc.BoolInt32(c <= int32('\n'))
			}
			v2 = v3
		} else {
			if v5 = c <= int32('\r'); !v5 {
				if c < int32('"') {
					v4 = libc.BoolInt32(c == int32(' '))
				} else {
					v4 = libc.BoolInt32(c <= int32('"'))
				}
			}
			v2 = libc.BoolInt32(v5 || v4 != 0)
		}
		v1 = v2
	} else {
		if v10 = c <= int32('\''); !v10 {
			if c < int32('<') {
				if c < int32(':') {
					v7 = libc.BoolInt32(c == int32('/'))
				} else {
					v7 = libc.BoolInt32(c <= int32(':'))
				}
				v6 = v7
			} else {
				if v9 = c <= int32('>'); !v9 {
					if c < int32('}') {
						v8 = libc.BoolInt32(c == int32('{'))
					} else {
						v8 = libc.BoolInt32(c <= int32('}'))
					}
				}
				v6 = libc.BoolInt32(v9 || v8 != 0)
			}
		}
		v1 = libc.BoolInt32(v10 || v6 != 0)
	}
	return uint8(libc.BoolInt32(v1 != 0))
}

func ts_lex(tls *libc.TLS, lexer uintptr, state TSStateId) (r uint8) {
	var eof, result, skip uint8
	var lookahead int32_t
	_, _, _, _ = eof, lookahead, result, skip
	result = libc.BoolUint8(false1 != 0)
	skip = libc.BoolUint8(false1 != 0)
	eof = libc.BoolUint8(false1 != 0)
	goto start
	goto next_state
next_state:
	;
	(*(*func(*libc.TLS, uintptr, uint8))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fadvance})))(tls, lexer, skip)
	goto start
start:
	;
	skip = libc.BoolUint8(false1 != 0)
	lookahead = (*TSLexer)(unsafe.Pointer(lexer)).Flookahead
	eof = (*(*func(*libc.TLS, uintptr) uint8)(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Feof})))(tls, lexer)
	switch int32(state) {
	case 0:
		if eof != 0 {
			state = uint16(134)
			goto next_state
		}
		if lookahead == int32('"') {
			state = uint16(189)
			goto next_state
		}
		if lookahead == int32('#') {
			state = uint16(25)
			goto next_state
		}
		if lookahead == int32('\'') {
			state = uint16(186)
			goto next_state
		}
		if lookahead == int32('-') {
			state = uint16(5)
			goto next_state
		}
		if lookahead == int32('.') {
			state = uint16(19)
			goto next_state
		}
		if lookahead == int32('/') {
			state = uint16(22)
			goto next_state
		}
		if lookahead == int32(':') {
			state = uint16(185)
			goto next_state
		}
		if lookahead == int32('<') {
			state = uint16(136)
			goto next_state
		}
		if lookahead == int32('=') {
			state = uint16(147)
			goto next_state
		}
		if lookahead == int32('>') {
			state = uint16(139)
			goto next_state
		}
		if lookahead == int32('^') {
			state = uint16(151)
			goto next_state
		}
		if lookahead == int32('a') {
			state = uint16(95)
			goto next_state
		}
		if lookahead == int32('c') {
			state = uint16(26)
			goto next_state
		}
		if lookahead == int32('e') {
			state = uint16(71)
			goto next_state
		}
		if lookahead == int32('f') {
			state = uint16(84)
			goto next_state
		}
		if lookahead == int32('h') {
			state = uint16(87)
			goto next_state
		}
		if lookahead == int32('i') {
			state = uint16(54)
			goto next_state
		}
		if lookahead == int32('l') {
			state = uint16(45)
			goto next_state
		}
		if lookahead == int32('m') {
			state = uint16(28)
			goto next_state
		}
		if lookahead == int32('o') {
			state = uint16(80)
			goto next_state
		}
		if lookahead == int32('s') {
			state = uint16(59)
			goto next_state
		}
		if lookahead == int32('u') {
			state = uint16(78)
			goto next_state
		}
		if lookahead == int32('v') {
			state = uint16(30)
			goto next_state
		}
		if lookahead == int32('{') {
			state = uint16(145)
			goto next_state
		}
		if lookahead == int32('}') {
			state = uint16(153)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			skip = libc.BoolUint8(true1 != 0)
			state = uint16(0)
			goto next_state
		}
		return result
	case int32(1):
		if lookahead == int32('"') {
			state = uint16(189)
			goto next_state
		}
		if lookahead == int32('\'') {
			state = uint16(186)
			goto next_state
		}
		if lookahead == int32('{') {
			state = uint16(142)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			skip = libc.BoolUint8(true1 != 0)
			state = uint16(1)
			goto next_state
		}
		if lookahead != 0 && (lookahead < int32('<') || int32('>') < lookahead) && lookahead != int32('}') {
			state = uint16(192)
			goto next_state
		}
		return result
	case int32(2):
		if lookahead == int32('"') {
			state = uint16(189)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(190)
			goto next_state
		}
		if lookahead != 0 {
			state = uint16(191)
			goto next_state
		}
		return result
	case int32(3):
		if lookahead == int32('#') {
			state = uint16(195)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			skip = libc.BoolUint8(true1 != 0)
			state = uint16(3)
			goto next_state
		}
		if int32('a') <= lookahead && lookahead <= int32('z') {
			state = uint16(193)
			goto next_state
		}
		if lookahead == int32(':') || int32('A') <= lookahead && lookahead <= int32('Z') {
			state = uint16(203)
			goto next_state
		}
		return result
	case int32(4):
		if lookahead == int32('\'') {
			state = uint16(186)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(187)
			goto next_state
		}
		if lookahead != 0 {
			state = uint16(188)
			goto next_state
		}
		return result
	case int32(5):
		if lookahead == int32('-') {
			state = uint16(24)
			goto next_state
		}
		return result
	case int32(6):
		if lookahead == int32('-') {
			state = uint16(33)
			goto next_state
		}
		return result
	case int32(7):
		if lookahead == int32('-') {
			state = uint16(160)
			goto next_state
		}
		return result
	case int32(8):
		if lookahead == int32('-') {
			state = uint16(174)
			goto next_state
		}
		return result
	case int32(9):
		if lookahead == int32('-') {
			state = uint16(34)
			goto next_state
		}
		return result
	case int32(10):
		if lookahead == int32('-') {
			state = uint16(161)
			goto next_state
		}
		if lookahead == int32('<') {
			state = uint16(163)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(164)
			goto next_state
		}
		if lookahead != 0 {
			state = uint16(172)
			goto next_state
		}
		return result
	case int32(11):
		if lookahead == int32('-') {
			state = uint16(161)
			goto next_state
		}
		if lookahead == int32('{') {
			state = uint16(162)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(165)
			goto next_state
		}
		if lookahead != 0 {
			state = uint16(172)
			goto next_state
		}
		return result
	case int32(12):
		if lookahead == int32('-') {
			state = uint16(168)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(166)
			goto next_state
		}
		if lookahead != 0 {
			state = uint16(172)
			goto next_state
		}
		return result
	case int32(13):
		if lookahead == int32('-') {
			state = uint16(167)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(169)
			goto next_state
		}
		if lookahead != 0 {
			state = uint16(172)
			goto next_state
		}
		return result
	case int32(14):
		if lookahead == int32('-') {
			state = uint16(7)
			goto next_state
		}
		return result
	case int32(15):
		if lookahead == int32('-') {
			state = uint16(39)
			goto next_state
		}
		return result
	case int32(16):
		if lookahead == int32('-') {
			state = uint16(8)
			goto next_state
		}
		return result
	case int32(17):
		if lookahead == int32('.') {
			state = uint16(149)
			goto next_state
		}
		return result
	case int32(18):
		if lookahead == int32('.') {
			state = uint16(156)
			goto next_state
		}
		if lookahead == int32('=') {
			state = uint16(148)
			goto next_state
		}
		if lookahead == int32('^') {
			state = uint16(152)
			goto next_state
		}
		if lookahead == int32('{') {
			state = uint16(146)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(154)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('}') {
			state = uint16(158)
			goto next_state
		}
		return result
	case int32(19):
		if lookahead == int32('.') {
			state = uint16(17)
			goto next_state
		}
		return result
	case int32(20):
		if lookahead == int32('/') {
			state = uint16(22)
			goto next_state
		}
		if lookahead == int32(':') {
			state = uint16(185)
			goto next_state
		}
		if lookahead == int32('=') {
			state = uint16(147)
			goto next_state
		}
		if lookahead == int32('>') {
			state = uint16(139)
			goto next_state
		}
		if lookahead == int32('{') {
			state = uint16(142)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			skip = libc.BoolUint8(true1 != 0)
			state = uint16(20)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('"') && lookahead != int32('\'') && lookahead != int32('<') && lookahead != int32('}') {
			state = uint16(205)
			goto next_state
		}
		return result
	case int32(21):
		if lookahead == int32('<') {
			state = uint16(135)
			goto next_state
		}
		if lookahead == int32('{') {
			state = uint16(144)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			skip = libc.BoolUint8(true1 != 0)
			state = uint16(21)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('>') && lookahead != int32('}') {
			state = uint16(227)
			goto next_state
		}
		return result
	case int32(22):
		if lookahead == int32('>') {
			state = uint16(141)
			goto next_state
		}
		return result
	case int32(23):
		if lookahead == int32('>') {
			state = uint16(173)
			goto next_state
		}
		return result
	case int32(24):
		if lookahead == int32('>') {
			state = uint16(173)
			goto next_state
		}
		if lookahead == int32('}') {
			state = uint16(175)
			goto next_state
		}
		return result
	case int32(25):
		if lookahead == int32('M') {
			state = uint16(29)
			goto next_state
		}
		return result
	case int32(26):
		if lookahead == int32('a') {
			state = uint16(106)
			goto next_state
		}
		return result
	case int32(27):
		if lookahead == int32('a') {
			state = uint16(94)
			goto next_state
		}
		if lookahead == int32('h') {
			state = uint16(31)
			goto next_state
		}
		if lookahead == int32('l') {
			state = uint16(61)
			goto next_state
		}
		return result
	case int32(28):
		if lookahead == int32('a') {
			state = uint16(110)
			goto next_state
		}
		return result
	case int32(29):
		if lookahead == int32('a') {
			state = uint16(99)
			goto next_state
		}
		return result
	case int32(30):
		if lookahead == int32('a') {
			state = uint16(68)
			goto next_state
		}
		return result
	case int32(31):
		if lookahead == int32('a') {
			state = uint16(79)
			goto next_state
		}
		return result
	case int32(32):
		if lookahead == int32('b') {
			state = uint16(74)
			goto next_state
		}
		return result
	case int32(33):
		if lookahead == int32('b') {
			state = uint16(69)
			goto next_state
		}
		if lookahead == int32('c') {
			state = uint16(27)
			goto next_state
		}
		if lookahead == int32('f') {
			state = uint16(85)
			goto next_state
		}
		if lookahead == int32('k') {
			state = uint16(48)
			goto next_state
		}
		if lookahead == int32('s') {
			state = uint16(113)
			goto next_state
		}
		if lookahead == int32('w') {
			state = uint16(60)
			goto next_state
		}
		return result
	case int32(34):
		if lookahead == int32('b') {
			state = uint16(73)
			goto next_state
		}
		if lookahead == int32('f') {
			state = uint16(91)
			goto next_state
		}
		if lookahead == int32('k') {
			state = uint16(53)
			goto next_state
		}
		return result
	case int32(35):
		if lookahead == int32('c') {
			state = uint16(58)
			goto next_state
		}
		return result
	case int32(36):
		if lookahead == int32('c') {
			state = uint16(66)
			goto next_state
		}
		return result
	case int32(37):
		if lookahead == int32('c') {
			state = uint16(67)
			goto next_state
		}
		return result
	case int32(38):
		if lookahead == int32('c') {
			state = uint16(118)
			goto next_state
		}
		return result
	case int32(39):
		if lookahead == int32('c') {
			state = uint16(72)
			goto next_state
		}
		return result
	case int32(40):
		if lookahead == int32('c') {
			state = uint16(119)
			goto next_state
		}
		return result
	case int32(41):
		if lookahead == int32('d') {
			state = uint16(86)
			goto next_state
		}
		return result
	case int32(42):
		if lookahead == int32('d') {
			state = uint16(88)
			goto next_state
		}
		return result
	case int32(43):
		if lookahead == int32('d') {
			state = uint16(89)
			goto next_state
		}
		if lookahead == int32('u') {
			state = uint16(92)
			goto next_state
		}
		return result
	case int32(44):
		if lookahead == int32('d') {
			state = uint16(90)
			goto next_state
		}
		if lookahead == int32('u') {
			state = uint16(93)
			goto next_state
		}
		return result
	case int32(45):
		if lookahead == int32('e') {
			state = uint16(109)
			goto next_state
		}
		return result
	case int32(46):
		if lookahead == int32('e') {
			state = uint16(180)
			goto next_state
		}
		return result
	case int32(47):
		if lookahead == int32('e') {
			state = uint16(182)
			goto next_state
		}
		return result
	case int32(48):
		if lookahead == int32('e') {
			state = uint16(125)
			goto next_state
		}
		return result
	case int32(49):
		if lookahead == int32('e') {
			state = uint16(215)
			goto next_state
		}
		return result
	case int32(50):
		if lookahead == int32('e') {
			state = uint16(108)
			goto next_state
		}
		return result
	case int32(51):
		if lookahead == int32('e') {
			state = uint16(103)
			goto next_state
		}
		return result
	case int32(52):
		if lookahead == int32('e') {
			state = uint16(15)
			goto next_state
		}
		return result
	case int32(53):
		if lookahead == int32('e') {
			state = uint16(126)
			goto next_state
		}
		return result
	case int32(54):
		if lookahead == int32('f') {
			state = uint16(177)
			goto next_state
		}
		return result
	case int32(55):
		if lookahead == int32('f') {
			state = uint16(183)
			goto next_state
		}
		return result
	case int32(56):
		if lookahead == int32('g') {
			state = uint16(101)
			goto next_state
		}
		return result
	case int32(57):
		if lookahead == int32('g') {
			state = uint16(49)
			goto next_state
		}
		return result
	case int32(58):
		if lookahead == int32('h') {
			state = uint16(184)
			goto next_state
		}
		return result
	case int32(59):
		if lookahead == int32('h') {
			state = uint16(83)
			goto next_state
		}
		return result
	case int32(60):
		if lookahead == int32('i') {
			state = uint16(81)
			goto next_state
		}
		return result
	case int32(61):
		if lookahead == int32('i') {
			state = uint16(36)
			goto next_state
		}
		return result
	case int32(62):
		if lookahead == int32('i') {
			state = uint16(111)
			goto next_state
		}
		return result
	case int32(63):
		if lookahead == int32('i') {
			state = uint16(37)
			goto next_state
		}
		return result
	case int32(64):
		if lookahead == int32('k') {
			state = uint16(210)
			goto next_state
		}
		return result
	case int32(65):
		if lookahead == int32('k') {
			state = uint16(41)
			goto next_state
		}
		return result
	case int32(66):
		if lookahead == int32('k') {
			state = uint16(211)
			goto next_state
		}
		return result
	case int32(67):
		if lookahead == int32('k') {
			state = uint16(212)
			goto next_state
		}
		return result
	case int32(68):
		if lookahead == int32('l') {
			state = uint16(117)
			goto next_state
		}
		return result
	case int32(69):
		if lookahead == int32('l') {
			state = uint16(114)
			goto next_state
		}
		return result
	case int32(70):
		if lookahead == int32('l') {
			state = uint16(50)
			goto next_state
		}
		return result
	case int32(71):
		if lookahead == int32('l') {
			state = uint16(107)
			goto next_state
		}
		return result
	case int32(72):
		if lookahead == int32('l') {
			state = uint16(63)
			goto next_state
		}
		return result
	case int32(73):
		if lookahead == int32('l') {
			state = uint16(116)
			goto next_state
		}
		return result
	case int32(74):
		if lookahead == int32('m') {
			state = uint16(62)
			goto next_state
		}
		return result
	case int32(75):
		if lookahead == int32('n') {
			state = uint16(137)
			goto next_state
		}
		return result
	case int32(76):
		if lookahead == int32('n') {
			state = uint16(217)
			goto next_state
		}
		return result
	case int32(77):
		if lookahead == int32('n') {
			state = uint16(221)
			goto next_state
		}
		return result
	case int32(78):
		if lookahead == int32('n') {
			state = uint16(70)
			goto next_state
		}
		return result
	case int32(79):
		if lookahead == int32('n') {
			state = uint16(57)
			goto next_state
		}
		return result
	case int32(80):
		if lookahead == int32('n') {
			state = uint16(6)
			goto next_state
		}
		return result
	case int32(81):
		if lookahead == int32('n') {
			state = uint16(42)
			goto next_state
		}
		return result
	case int32(82):
		if lookahead == int32('o') {
			state = uint16(64)
			goto next_state
		}
		return result
	case int32(83):
		if lookahead == int32('o') {
			state = uint16(120)
			goto next_state
		}
		return result
	case int32(84):
		if lookahead == int32('o') {
			state = uint16(96)
			goto next_state
		}
		return result
	case int32(85):
		if lookahead == int32('o') {
			state = uint16(38)
			goto next_state
		}
		return result
	case int32(86):
		if lookahead == int32('o') {
			state = uint16(121)
			goto next_state
		}
		return result
	case int32(87):
		if lookahead == int32('o') {
			state = uint16(82)
			goto next_state
		}
		return result
	case int32(88):
		if lookahead == int32('o') {
			state = uint16(122)
			goto next_state
		}
		return result
	case int32(89):
		if lookahead == int32('o') {
			state = uint16(123)
			goto next_state
		}
		return result
	case int32(90):
		if lookahead == int32('o') {
			state = uint16(124)
			goto next_state
		}
		return result
	case int32(91):
		if lookahead == int32('o') {
			state = uint16(40)
			goto next_state
		}
		return result
	case int32(92):
		if lookahead == int32('p') {
			state = uint16(218)
			goto next_state
		}
		return result
	case int32(93):
		if lookahead == int32('p') {
			state = uint16(222)
			goto next_state
		}
		return result
	case int32(94):
		if lookahead == int32('p') {
			state = uint16(112)
			goto next_state
		}
		return result
	case int32(95):
		if lookahead == int32('r') {
			state = uint16(56)
			goto next_state
		}
		return result
	case int32(96):
		if lookahead == int32('r') {
			state = uint16(179)
			goto next_state
		}
		return result
	case int32(97):
		if lookahead == int32('r') {
			state = uint16(213)
			goto next_state
		}
		return result
	case int32(98):
		if lookahead == int32('r') {
			state = uint16(220)
			goto next_state
		}
		return result
	case int32(99):
		if lookahead == int32('r') {
			state = uint16(65)
			goto next_state
		}
		return result
	case int32(100):
		if lookahead == int32('r') {
			state = uint16(52)
			goto next_state
		}
		return result
	case int32(101):
		if lookahead == int32('s') {
			state = uint16(208)
			goto next_state
		}
		return result
	case int32(102):
		if lookahead == int32('s') {
			state = uint16(178)
			goto next_state
		}
		return result
	case int32(103):
		if lookahead == int32('s') {
			state = uint16(209)
			goto next_state
		}
		return result
	case int32(104):
		if lookahead == int32('s') {
			state = uint16(214)
			goto next_state
		}
		return result
	case int32(105):
		if lookahead == int32('s') {
			state = uint16(219)
			goto next_state
		}
		return result
	case int32(106):
		if lookahead == int32('s') {
			state = uint16(46)
			goto next_state
		}
		return result
	case int32(107):
		if lookahead == int32('s') {
			state = uint16(47)
			goto next_state
		}
		return result
	case int32(108):
		if lookahead == int32('s') {
			state = uint16(102)
			goto next_state
		}
		return result
	case int32(109):
		if lookahead == int32('t') {
			state = uint16(207)
			goto next_state
		}
		return result
	case int32(110):
		if lookahead == int32('t') {
			state = uint16(35)
			goto next_state
		}
		return result
	case int32(111):
		if lookahead == int32('t') {
			state = uint16(216)
			goto next_state
		}
		return result
	case int32(112):
		if lookahead == int32('t') {
			state = uint16(115)
			goto next_state
		}
		return result
	case int32(113):
		if lookahead == int32('u') {
			state = uint16(32)
			goto next_state
		}
		return result
	case int32(114):
		if lookahead == int32('u') {
			state = uint16(97)
			goto next_state
		}
		return result
	case int32(115):
		if lookahead == int32('u') {
			state = uint16(100)
			goto next_state
		}
		return result
	case int32(116):
		if lookahead == int32('u') {
			state = uint16(98)
			goto next_state
		}
		return result
	case int32(117):
		if lookahead == int32('u') {
			state = uint16(51)
			goto next_state
		}
		return result
	case int32(118):
		if lookahead == int32('u') {
			state = uint16(104)
			goto next_state
		}
		return result
	case int32(119):
		if lookahead == int32('u') {
			state = uint16(105)
			goto next_state
		}
		return result
	case int32(120):
		if lookahead == int32('w') {
			state = uint16(206)
			goto next_state
		}
		return result
	case int32(121):
		if lookahead == int32('w') {
			state = uint16(75)
			goto next_state
		}
		return result
	case int32(122):
		if lookahead == int32('w') {
			state = uint16(9)
			goto next_state
		}
		return result
	case int32(123):
		if lookahead == int32('w') {
			state = uint16(76)
			goto next_state
		}
		return result
	case int32(124):
		if lookahead == int32('w') {
			state = uint16(77)
			goto next_state
		}
		return result
	case int32(125):
		if lookahead == int32('y') {
			state = uint16(43)
			goto next_state
		}
		return result
	case int32(126):
		if lookahead == int32('y') {
			state = uint16(44)
			goto next_state
		}
		return result
	case int32(127):
		if lookahead == int32('{') {
			state = uint16(146)
			goto next_state
		}
		if lookahead == int32('}') {
			state = uint16(153)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(157)
			goto next_state
		}
		if lookahead != 0 {
			state = uint16(158)
			goto next_state
		}
		return result
	case int32(128):
		if lookahead == int32('}') {
			state = uint16(175)
			goto next_state
		}
		return result
	case int32(129):
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(129)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('<') && lookahead != int32('>') && lookahead != int32('{') && lookahead != int32('}') {
			state = uint16(227)
			goto next_state
		}
		return result
	case int32(130):
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			skip = libc.BoolUint8(true1 != 0)
			state = uint16(130)
			goto next_state
		}
		if lookahead == int32('#') || lookahead == int32(':') || int32('A') <= lookahead && lookahead <= int32('Z') {
			state = uint16(203)
			goto next_state
		}
		return result
	case int32(131):
		if eof != 0 {
			state = uint16(134)
			goto next_state
		}
		if lookahead == int32('-') {
			state = uint16(223)
			goto next_state
		}
		if lookahead == int32('<') {
			state = uint16(136)
			goto next_state
		}
		if lookahead == int32('{') {
			state = uint16(143)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			skip = libc.BoolUint8(true1 != 0)
			state = uint16(131)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('>') && lookahead != int32('}') {
			state = uint16(227)
			goto next_state
		}
		return result
	case int32(132):
		if eof != 0 {
			state = uint16(134)
			goto next_state
		}
		if lookahead == int32('-') {
			state = uint16(224)
			goto next_state
		}
		if lookahead == int32('<') {
			state = uint16(136)
			goto next_state
		}
		if lookahead == int32('{') {
			state = uint16(143)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			skip = libc.BoolUint8(true1 != 0)
			state = uint16(132)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('>') && lookahead != int32('}') {
			state = uint16(227)
			goto next_state
		}
		return result
	case int32(133):
		if eof != 0 {
			state = uint16(134)
			goto next_state
		}
		if lookahead == int32('<') {
			state = uint16(136)
			goto next_state
		}
		if lookahead == int32('{') {
			state = uint16(143)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			skip = libc.BoolUint8(true1 != 0)
			state = uint16(133)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('>') && lookahead != int32('}') {
			state = uint16(227)
			goto next_state
		}
		return result
	case int32(134):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(ts_builtin_sym_end)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(135):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LT)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('!') {
			state = uint16(14)
			goto next_state
		}
		return result
	case int32(136):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LT)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('!') {
			state = uint16(14)
			goto next_state
		}
		if lookahead == int32('/') {
			state = uint16(140)
			goto next_state
		}
		return result
	case int32(137):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_POUNDMarkdown)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(138):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_POUNDMarkdown)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if !(sym_component_name_character_set_1(tls, lookahead) != 0) {
			state = uint16(204)
			goto next_state
		}
		return result
	case int32(139):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_GT)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(140):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LT_SLASH)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(141):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_SLASH_GT)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(142):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LBRACE)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(143):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LBRACE)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('!') {
			state = uint16(16)
			goto next_state
		}
		if lookahead == int32('#') {
			state = uint16(176)
			goto next_state
		}
		return result
	case int32(144):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LBRACE)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('!') {
			state = uint16(16)
			goto next_state
		}
		if lookahead == int32('#') {
			state = uint16(176)
			goto next_state
		}
		if lookahead == int32('/') {
			state = uint16(181)
			goto next_state
		}
		return result
	case int32(145):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LBRACE)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('!') {
			state = uint16(16)
			goto next_state
		}
		if lookahead == int32('#') {
			state = uint16(176)
			goto next_state
		}
		if lookahead == int32('/') {
			state = uint16(181)
			goto next_state
		}
		if lookahead == int32('}') {
			state = uint16(159)
			goto next_state
		}
		return result
	case int32(146):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LBRACE)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('}') {
			state = uint16(159)
			goto next_state
		}
		return result
	case int32(147):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_EQ)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(148):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_EQ)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead != 0 && lookahead != int32('{') && lookahead != int32('}') {
			state = uint16(158)
			goto next_state
		}
		return result
	case int32(149):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_DOT_DOT_DOT)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(150):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_DOT_DOT_DOT)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead != 0 && lookahead != int32('{') && lookahead != int32('}') {
			state = uint16(158)
			goto next_state
		}
		return result
	case int32(151):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_CARET)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(152):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_CARET)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead != 0 && lookahead != int32('{') && lookahead != int32('}') {
			state = uint16(158)
			goto next_state
		}
		return result
	case int32(153):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_RBRACE)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(154):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym_expression_value_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('.') {
			state = uint16(156)
			goto next_state
		}
		if lookahead == int32('=') {
			state = uint16(148)
			goto next_state
		}
		if lookahead == int32('^') {
			state = uint16(152)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(154)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('{') && lookahead != int32('}') {
			state = uint16(158)
			goto next_state
		}
		return result
	case int32(155):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym_expression_value_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('.') {
			state = uint16(150)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('{') && lookahead != int32('}') {
			state = uint16(158)
			goto next_state
		}
		return result
	case int32(156):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym_expression_value_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('.') {
			state = uint16(155)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('{') && lookahead != int32('}') {
			state = uint16(158)
			goto next_state
		}
		return result
	case int32(157):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym_expression_value_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(157)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('{') && lookahead != int32('}') {
			state = uint16(158)
			goto next_state
		}
		return result
	case int32(158):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym_expression_value_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead != 0 && lookahead != int32('{') && lookahead != int32('}') {
			state = uint16(158)
			goto next_state
		}
		return result
	case int32(159):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LBRACE_RBRACE)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(160):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LT_BANG_DASH_DASH)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(161):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym__public_comment_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(162):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym__public_comment_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('!') {
			state = uint16(171)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('-') {
			state = uint16(172)
			goto next_state
		}
		return result
	case int32(163):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym__public_comment_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('!') {
			state = uint16(170)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('-') {
			state = uint16(172)
			goto next_state
		}
		return result
	case int32(164):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym__public_comment_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('-') {
			state = uint16(161)
			goto next_state
		}
		if lookahead == int32('<') {
			state = uint16(163)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(164)
			goto next_state
		}
		if lookahead != 0 {
			state = uint16(172)
			goto next_state
		}
		return result
	case int32(165):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym__public_comment_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('-') {
			state = uint16(161)
			goto next_state
		}
		if lookahead == int32('{') {
			state = uint16(162)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(165)
			goto next_state
		}
		if lookahead != 0 {
			state = uint16(172)
			goto next_state
		}
		return result
	case int32(166):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym__public_comment_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('-') {
			state = uint16(168)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(166)
			goto next_state
		}
		if lookahead != 0 {
			state = uint16(172)
			goto next_state
		}
		return result
	case int32(167):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym__public_comment_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('-') {
			state = uint16(128)
			goto next_state
		}
		return result
	case int32(168):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym__public_comment_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('-') {
			state = uint16(23)
			goto next_state
		}
		return result
	case int32(169):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym__public_comment_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('-') {
			state = uint16(167)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(169)
			goto next_state
		}
		if lookahead != 0 {
			state = uint16(172)
			goto next_state
		}
		return result
	case int32(170):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym__public_comment_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('-') {
			state = uint16(7)
			goto next_state
		}
		if lookahead != 0 {
			state = uint16(172)
			goto next_state
		}
		return result
	case int32(171):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym__public_comment_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('-') {
			state = uint16(8)
			goto next_state
		}
		if lookahead != 0 {
			state = uint16(172)
			goto next_state
		}
		return result
	case int32(172):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym__public_comment_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead != 0 && lookahead != int32('-') {
			state = uint16(172)
			goto next_state
		}
		return result
	case int32(173):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_DASH_DASH_GT)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(174):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LBRACE_BANG_DASH_DASH)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(175):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_DASH_DASH_RBRACE)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(176):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LBRACE_POUND)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(177):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_if)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(178):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_unless)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(179):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_for)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(180):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_case)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(181):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LBRACE_SLASH)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(182):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_else)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('i') {
			state = uint16(55)
			goto next_state
		}
		return result
	case int32(183):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_elseif)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(184):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_match)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(185):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_COLON)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(186):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_SQUOTE)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(187):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym_quoted_attribute_value_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(187)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('\'') {
			state = uint16(188)
			goto next_state
		}
		return result
	case int32(188):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym_quoted_attribute_value_token1)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead != 0 && lookahead != int32('\'') {
			state = uint16(188)
			goto next_state
		}
		return result
	case int32(189):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_DQUOTE)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(190):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym_quoted_attribute_value_token2)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(190)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('"') {
			state = uint16(191)
			goto next_state
		}
		return result
	case int32(191):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(aux_sym_quoted_attribute_value_token2)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead != 0 && lookahead != int32('"') {
			state = uint16(191)
			goto next_state
		}
		return result
	case int32(192):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_attribute_value)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if !(sym_attribute_value_character_set_1(tls, lookahead) != 0) {
			state = uint16(192)
			goto next_state
		}
		return result
	case int32(193):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_tag_name)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if int32('a') <= lookahead && lookahead <= int32('z') {
			state = uint16(193)
			goto next_state
		}
		if !(sym_component_name_character_set_1(tls, lookahead) != 0) {
			state = uint16(194)
			goto next_state
		}
		return result
	case int32(194):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_tag_name)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if !(sym_component_name_character_set_1(tls, lookahead) != 0) {
			state = uint16(194)
			goto next_state
		}
		return result
	case int32(195):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_component_name)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('M') {
			state = uint16(196)
			goto next_state
		}
		if lookahead == int32('#') || lookahead == int32(':') || int32('A') <= lookahead && lookahead <= int32('Z') {
			state = uint16(203)
			goto next_state
		}
		if !(sym_component_name_character_set_1(tls, lookahead) != 0) {
			state = uint16(204)
			goto next_state
		}
		return result
	case int32(196):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_component_name)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('a') {
			state = uint16(201)
			goto next_state
		}
		if lookahead == int32('#') || lookahead == int32(':') || int32('A') <= lookahead && lookahead <= int32('Z') {
			state = uint16(203)
			goto next_state
		}
		if !(sym_component_name_character_set_1(tls, lookahead) != 0) {
			state = uint16(204)
			goto next_state
		}
		return result
	case int32(197):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_component_name)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('d') {
			state = uint16(200)
			goto next_state
		}
		if !(sym_component_name_character_set_1(tls, lookahead) != 0) {
			state = uint16(204)
			goto next_state
		}
		return result
	case int32(198):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_component_name)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('k') {
			state = uint16(197)
			goto next_state
		}
		if !(sym_component_name_character_set_1(tls, lookahead) != 0) {
			state = uint16(204)
			goto next_state
		}
		return result
	case int32(199):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_component_name)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('n') {
			state = uint16(138)
			goto next_state
		}
		if !(sym_component_name_character_set_1(tls, lookahead) != 0) {
			state = uint16(204)
			goto next_state
		}
		return result
	case int32(200):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_component_name)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('o') {
			state = uint16(202)
			goto next_state
		}
		if !(sym_component_name_character_set_1(tls, lookahead) != 0) {
			state = uint16(204)
			goto next_state
		}
		return result
	case int32(201):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_component_name)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('r') {
			state = uint16(198)
			goto next_state
		}
		if !(sym_component_name_character_set_1(tls, lookahead) != 0) {
			state = uint16(204)
			goto next_state
		}
		return result
	case int32(202):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_component_name)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('w') {
			state = uint16(199)
			goto next_state
		}
		if !(sym_component_name_character_set_1(tls, lookahead) != 0) {
			state = uint16(204)
			goto next_state
		}
		return result
	case int32(203):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_component_name)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('#') || lookahead == int32(':') || int32('A') <= lookahead && lookahead <= int32('Z') {
			state = uint16(203)
			goto next_state
		}
		if !(sym_component_name_character_set_1(tls, lookahead) != 0) {
			state = uint16(204)
			goto next_state
		}
		return result
	case int32(204):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_component_name)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if !(sym_component_name_character_set_1(tls, lookahead) != 0) {
			state = uint16(204)
			goto next_state
		}
		return result
	case int32(205):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_attribute_name)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if !(sym_attribute_name_character_set_1(tls, lookahead) != 0) {
			state = uint16(205)
			goto next_state
		}
		return result
	case int32(206):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_show)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(207):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_let)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(208):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_args)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(209):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_values)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(210):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_hook)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(211):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_on_DASHclick)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(212):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_on_DASHcapture_DASHclick)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(213):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_on_DASHblur)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(214):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_on_DASHfocus)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(215):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_on_DASHchange)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(216):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_on_DASHsubmit)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(217):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_on_DASHkeydown)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(218):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_on_DASHkeyup)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(219):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_on_DASHwindow_DASHfocus)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(220):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_on_DASHwindow_DASHblur)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(221):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_on_DASHwindow_DASHkeydown)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(222):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_on_DASHwindow_DASHkeyup)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(223):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_text)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('-') {
			state = uint16(225)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(129)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('<') && lookahead != int32('>') && lookahead != int32('{') && lookahead != int32('}') {
			state = uint16(227)
			goto next_state
		}
		return result
	case int32(224):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_text)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('-') {
			state = uint16(226)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(129)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('<') && lookahead != int32('>') && lookahead != int32('{') && lookahead != int32('}') {
			state = uint16(227)
			goto next_state
		}
		return result
	case int32(225):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_text)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('>') {
			state = uint16(173)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(129)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('<') && lookahead != int32('{') && lookahead != int32('}') {
			state = uint16(227)
			goto next_state
		}
		return result
	case int32(226):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_text)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('}') {
			state = uint16(175)
			goto next_state
		}
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(129)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('<') && lookahead != int32('>') && lookahead != int32('{') {
			state = uint16(227)
			goto next_state
		}
		return result
	case int32(227):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_text)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('\t') || lookahead == int32('\n') || lookahead == int32('\r') || lookahead == int32(' ') {
			state = uint16(129)
			goto next_state
		}
		if lookahead != 0 && lookahead != int32('<') && lookahead != int32('>') && lookahead != int32('{') && lookahead != int32('}') {
			state = uint16(227)
			goto next_state
		}
		return result
	default:
		return libc.BoolUint8(false1 != 0)
	}
	return r
}

var ts_lex_modes = [160]TSLexMode{
	0: {},
	1: {
		Flex_state: uint16(133),
	},
	2: {
		Flex_state: uint16(21),
	},
	3: {
		Flex_state: uint16(21),
	},
	4: {
		Flex_state: uint16(21),
	},
	5: {
		Flex_state: uint16(21),
	},
	6: {
		Flex_state: uint16(133),
	},
	7: {
		Flex_state: uint16(133),
	},
	8: {
		Flex_state: uint16(133),
	},
	9: {
		Flex_state: uint16(133),
	},
	10: {
		Flex_state: uint16(21),
	},
	11: {
		Flex_state: uint16(133),
	},
	12: {
		Flex_state: uint16(133),
	},
	13: {
		Flex_state: uint16(133),
	},
	14: {
		Flex_state: uint16(133),
	},
	15: {
		Flex_state: uint16(133),
	},
	16: {
		Flex_state: uint16(133),
	},
	17: {},
	18: {
		Flex_state: uint16(20),
	},
	19: {
		Flex_state: uint16(20),
	},
	20: {
		Flex_state: uint16(20),
	},
	21: {
		Flex_state: uint16(20),
	},
	22: {
		Flex_state: uint16(20),
	},
	23: {
		Flex_state: uint16(131),
	},
	24: {
		Flex_state: uint16(132),
	},
	25: {
		Flex_state: uint16(20),
	},
	26: {
		Flex_state: uint16(20),
	},
	27: {},
	28: {
		Flex_state: uint16(20),
	},
	29: {
		Flex_state: uint16(20),
	},
	30: {
		Flex_state: uint16(133),
	},
	31: {
		Flex_state: uint16(133),
	},
	32: {
		Flex_state: uint16(133),
	},
	33: {
		Flex_state: uint16(133),
	},
	34: {
		Flex_state: uint16(133),
	},
	35: {
		Flex_state: uint16(133),
	},
	36: {
		Flex_state: uint16(133),
	},
	37: {
		Flex_state: uint16(133),
	},
	38: {
		Flex_state: uint16(133),
	},
	39: {
		Flex_state: uint16(133),
	},
	40: {
		Flex_state: uint16(133),
	},
	41: {
		Flex_state: uint16(133),
	},
	42: {
		Flex_state: uint16(133),
	},
	43: {
		Flex_state: uint16(133),
	},
	44: {
		Flex_state: uint16(133),
	},
	45: {
		Flex_state: uint16(20),
	},
	46: {
		Flex_state: uint16(133),
	},
	47: {
		Flex_state: uint16(133),
	},
	48: {
		Flex_state: uint16(20),
	},
	49: {
		Flex_state: uint16(133),
	},
	50: {
		Flex_state: uint16(133),
	},
	51: {
		Flex_state: uint16(21),
	},
	52: {
		Flex_state: uint16(21),
	},
	53: {
		Flex_state: uint16(18),
	},
	54: {
		Flex_state: uint16(21),
	},
	55: {
		Flex_state: uint16(21),
	},
	56: {
		Flex_state: uint16(21),
	},
	57: {
		Flex_state: uint16(133),
	},
	58: {
		Flex_state: uint16(133),
	},
	59: {
		Flex_state: uint16(18),
	},
	60: {
		Flex_state: uint16(18),
	},
	61: {
		Flex_state: uint16(21),
	},
	62: {
		Flex_state: uint16(21),
	},
	63: {
		Flex_state: uint16(21),
	},
	64: {
		Flex_state: uint16(21),
	},
	65: {
		Flex_state: uint16(21),
	},
	66: {
		Flex_state: uint16(21),
	},
	67: {
		Flex_state: uint16(21),
	},
	68: {
		Flex_state: uint16(21),
	},
	69: {
		Flex_state: uint16(21),
	},
	70: {
		Flex_state: uint16(21),
	},
	71: {
		Flex_state: uint16(21),
	},
	72: {
		Flex_state: uint16(21),
	},
	73: {
		Flex_state: uint16(21),
	},
	74: {
		Flex_state: uint16(21),
	},
	75: {
		Flex_state: uint16(133),
	},
	76: {
		Flex_state: uint16(21),
	},
	77: {
		Flex_state: uint16(133),
	},
	78: {
		Flex_state: uint16(21),
	},
	79: {
		Flex_state: uint16(21),
	},
	80: {
		Flex_state: uint16(21),
	},
	81: {
		Flex_state: uint16(21),
	},
	82: {
		Flex_state: uint16(21),
	},
	83: {
		Flex_state: uint16(1),
	},
	84: {
		Flex_state: uint16(1),
	},
	85: {
		Flex_state: uint16(20),
	},
	86: {
		Flex_state: uint16(127),
	},
	87: {
		Flex_state: uint16(127),
	},
	88: {
		Flex_state: uint16(20),
	},
	89: {
		Flex_state: uint16(20),
	},
	90: {
		Flex_state: uint16(20),
	},
	91: {},
	92: {
		Flex_state: uint16(20),
	},
	93: {},
	94: {
		Flex_state: uint16(20),
	},
	95: {
		Flex_state: uint16(20),
	},
	96: {},
	97: {
		Flex_state: uint16(127),
	},
	98: {
		Flex_state: uint16(11),
	},
	99: {
		Flex_state: uint16(127),
	},
	100: {
		Flex_state: uint16(127),
	},
	101: {
		Flex_state: uint16(127),
	},
	102: {
		Flex_state: uint16(127),
	},
	103: {
		Flex_state: uint16(127),
	},
	104: {
		Flex_state: uint16(10),
	},
	105: {
		Flex_state: uint16(11),
	},
	106: {
		Flex_state: uint16(10),
	},
	107: {
		Flex_state: uint16(3),
	},
	108: {
		Flex_state: uint16(12),
	},
	109: {
		Flex_state: uint16(12),
	},
	110: {
		Flex_state: uint16(13),
	},
	111: {
		Flex_state: uint16(13),
	},
	112: {
		Flex_state: uint16(3),
	},
	113: {
		Flex_state: uint16(13),
	},
	114: {
		Flex_state: uint16(12),
	},
	115: {
		Flex_state: uint16(13),
	},
	116: {
		Flex_state: uint16(12),
	},
	117: {},
	118: {},
	119: {
		Flex_state: uint16(2),
	},
	120: {
		Flex_state: uint16(4),
	},
	121: {
		Flex_state: uint16(3),
	},
	122: {},
	123: {},
	124: {},
	125: {},
	126: {},
	127: {},
	128: {},
	129: {
		Flex_state: uint16(133),
	},
	130: {},
	131: {},
	132: {},
	133: {},
	134: {},
	135: {
		Flex_state: uint16(133),
	},
	136: {},
	137: {},
	138: {},
	139: {},
	140: {},
	141: {},
	142: {},
	143: {},
	144: {},
	145: {},
	146: {},
	147: {},
	148: {},
	149: {},
	150: {},
	151: {
		Flex_state: uint16(130),
	},
	152: {
		Flex_state: uint16(133),
	},
	153: {},
	154: {
		Flex_state: uint16(3),
	},
	155: {
		Flex_state: uint16(130),
	},
	156: {},
	157: {},
	158: {
		Flex_state: uint16(133),
	},
	159: {},
}

var ts_parse_table = [2][85]uint16_t{
	0: {
		0:  uint16(1),
		1:  uint16(1),
		2:  uint16(1),
		3:  uint16(1),
		4:  uint16(1),
		5:  uint16(1),
		6:  uint16(1),
		7:  uint16(1),
		8:  uint16(1),
		9:  uint16(1),
		10: uint16(1),
		12: uint16(1),
		13: uint16(1),
		15: uint16(1),
		16: uint16(1),
		17: uint16(1),
		18: uint16(1),
		19: uint16(1),
		20: uint16(1),
		21: uint16(1),
		22: uint16(1),
		23: uint16(1),
		24: uint16(1),
		25: uint16(1),
		26: uint16(1),
		27: uint16(1),
		28: uint16(1),
		30: uint16(1),
		36: uint16(1),
		37: uint16(1),
		38: uint16(1),
		39: uint16(1),
		40: uint16(1),
		41: uint16(1),
		42: uint16(1),
		43: uint16(1),
		44: uint16(1),
		45: uint16(1),
		46: uint16(1),
		47: uint16(1),
		48: uint16(1),
		49: uint16(1),
		50: uint16(1),
		51: uint16(1),
		52: uint16(1),
	},
	1: {
		0:  uint16(3),
		1:  uint16(5),
		6:  uint16(7),
		13: uint16(9),
		16: uint16(11),
		18: uint16(13),
		53: uint16(15),
		54: uint16(136),
		55: uint16(16),
		56: uint16(16),
		57: uint16(16),
		58: uint16(16),
		59: uint16(129),
		61: uint16(9),
		63: uint16(33),
		64: uint16(11),
		66: uint16(30),
		67: uint16(16),
		69: uint16(16),
		70: uint16(49),
		71: uint16(49),
		72: uint16(2),
		81: uint16(16),
	},
}

var ts_small_parse_table = [2337]uint16_t{
	0:    uint16(16),
	1:    uint16(17),
	2:    uint16(1),
	3:    uint16(anon_sym_LT),
	4:    uint16(19),
	5:    uint16(1),
	6:    uint16(anon_sym_LBRACE),
	7:    uint16(21),
	8:    uint16(1),
	9:    uint16(anon_sym_LT_BANG_DASH_DASH),
	10:   uint16(23),
	11:   uint16(1),
	12:   uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	13:   uint16(25),
	14:   uint16(1),
	15:   uint16(anon_sym_LBRACE_POUND),
	16:   uint16(27),
	17:   uint16(1),
	18:   uint16(anon_sym_LBRACE_SLASH),
	19:   uint16(29),
	20:   uint16(1),
	21:   uint16(sym_text),
	22:   uint16(5),
	23:   uint16(1),
	24:   uint16(sym_start_block),
	25:   uint16(6),
	26:   uint16(1),
	27:   uint16(sym_start_tag),
	28:   uint16(15),
	29:   uint16(1),
	30:   uint16(sym_start_component),
	31:   uint16(39),
	32:   uint16(1),
	33:   uint16(sym_end_block),
	34:   uint16(61),
	35:   uint16(1),
	36:   uint16(sym_self_closing_component),
	37:   uint16(63),
	38:   uint16(1),
	39:   uint16(sym_self_closing_tag),
	40:   uint16(152),
	41:   uint16(1),
	42:   uint16(sym_start_markdown),
	43:   uint16(56),
	44:   uint16(2),
	45:   uint16(sym__public_comment),
	46:   uint16(sym__private_comment),
	47:   uint16(3),
	48:   uint16(8),
	49:   uint16(sym__node),
	50:   uint16(sym_tag),
	51:   uint16(sym_component),
	52:   uint16(sym_block),
	53:   uint16(sym_expression),
	54:   uint16(sym_comment),
	55:   uint16(sym_subblock),
	56:   uint16(aux_sym_block_repeat1),
	57:   uint16(16),
	58:   uint16(17),
	59:   uint16(1),
	60:   uint16(anon_sym_LT),
	61:   uint16(19),
	62:   uint16(1),
	63:   uint16(anon_sym_LBRACE),
	64:   uint16(21),
	65:   uint16(1),
	66:   uint16(anon_sym_LT_BANG_DASH_DASH),
	67:   uint16(23),
	68:   uint16(1),
	69:   uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	70:   uint16(25),
	71:   uint16(1),
	72:   uint16(anon_sym_LBRACE_POUND),
	73:   uint16(27),
	74:   uint16(1),
	75:   uint16(anon_sym_LBRACE_SLASH),
	76:   uint16(31),
	77:   uint16(1),
	78:   uint16(sym_text),
	79:   uint16(5),
	80:   uint16(1),
	81:   uint16(sym_start_block),
	82:   uint16(6),
	83:   uint16(1),
	84:   uint16(sym_start_tag),
	85:   uint16(15),
	86:   uint16(1),
	87:   uint16(sym_start_component),
	88:   uint16(34),
	89:   uint16(1),
	90:   uint16(sym_end_block),
	91:   uint16(61),
	92:   uint16(1),
	93:   uint16(sym_self_closing_component),
	94:   uint16(63),
	95:   uint16(1),
	96:   uint16(sym_self_closing_tag),
	97:   uint16(152),
	98:   uint16(1),
	99:   uint16(sym_start_markdown),
	100:  uint16(56),
	101:  uint16(2),
	102:  uint16(sym__public_comment),
	103:  uint16(sym__private_comment),
	104:  uint16(10),
	105:  uint16(8),
	106:  uint16(sym__node),
	107:  uint16(sym_tag),
	108:  uint16(sym_component),
	109:  uint16(sym_block),
	110:  uint16(sym_expression),
	111:  uint16(sym_comment),
	112:  uint16(sym_subblock),
	113:  uint16(aux_sym_block_repeat1),
	114:  uint16(16),
	115:  uint16(17),
	116:  uint16(1),
	117:  uint16(anon_sym_LT),
	118:  uint16(19),
	119:  uint16(1),
	120:  uint16(anon_sym_LBRACE),
	121:  uint16(21),
	122:  uint16(1),
	123:  uint16(anon_sym_LT_BANG_DASH_DASH),
	124:  uint16(23),
	125:  uint16(1),
	126:  uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	127:  uint16(25),
	128:  uint16(1),
	129:  uint16(anon_sym_LBRACE_POUND),
	130:  uint16(31),
	131:  uint16(1),
	132:  uint16(sym_text),
	133:  uint16(33),
	134:  uint16(1),
	135:  uint16(anon_sym_LBRACE_SLASH),
	136:  uint16(5),
	137:  uint16(1),
	138:  uint16(sym_start_block),
	139:  uint16(6),
	140:  uint16(1),
	141:  uint16(sym_start_tag),
	142:  uint16(15),
	143:  uint16(1),
	144:  uint16(sym_start_component),
	145:  uint16(61),
	146:  uint16(1),
	147:  uint16(sym_self_closing_component),
	148:  uint16(63),
	149:  uint16(1),
	150:  uint16(sym_self_closing_tag),
	151:  uint16(74),
	152:  uint16(1),
	153:  uint16(sym_end_block),
	154:  uint16(152),
	155:  uint16(1),
	156:  uint16(sym_start_markdown),
	157:  uint16(56),
	158:  uint16(2),
	159:  uint16(sym__public_comment),
	160:  uint16(sym__private_comment),
	161:  uint16(10),
	162:  uint16(8),
	163:  uint16(sym__node),
	164:  uint16(sym_tag),
	165:  uint16(sym_component),
	166:  uint16(sym_block),
	167:  uint16(sym_expression),
	168:  uint16(sym_comment),
	169:  uint16(sym_subblock),
	170:  uint16(aux_sym_block_repeat1),
	171:  uint16(16),
	172:  uint16(17),
	173:  uint16(1),
	174:  uint16(anon_sym_LT),
	175:  uint16(19),
	176:  uint16(1),
	177:  uint16(anon_sym_LBRACE),
	178:  uint16(21),
	179:  uint16(1),
	180:  uint16(anon_sym_LT_BANG_DASH_DASH),
	181:  uint16(23),
	182:  uint16(1),
	183:  uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	184:  uint16(25),
	185:  uint16(1),
	186:  uint16(anon_sym_LBRACE_POUND),
	187:  uint16(33),
	188:  uint16(1),
	189:  uint16(anon_sym_LBRACE_SLASH),
	190:  uint16(35),
	191:  uint16(1),
	192:  uint16(sym_text),
	193:  uint16(5),
	194:  uint16(1),
	195:  uint16(sym_start_block),
	196:  uint16(6),
	197:  uint16(1),
	198:  uint16(sym_start_tag),
	199:  uint16(15),
	200:  uint16(1),
	201:  uint16(sym_start_component),
	202:  uint16(61),
	203:  uint16(1),
	204:  uint16(sym_self_closing_component),
	205:  uint16(63),
	206:  uint16(1),
	207:  uint16(sym_self_closing_tag),
	208:  uint16(64),
	209:  uint16(1),
	210:  uint16(sym_end_block),
	211:  uint16(152),
	212:  uint16(1),
	213:  uint16(sym_start_markdown),
	214:  uint16(56),
	215:  uint16(2),
	216:  uint16(sym__public_comment),
	217:  uint16(sym__private_comment),
	218:  uint16(4),
	219:  uint16(8),
	220:  uint16(sym__node),
	221:  uint16(sym_tag),
	222:  uint16(sym_component),
	223:  uint16(sym_block),
	224:  uint16(sym_expression),
	225:  uint16(sym_comment),
	226:  uint16(sym_subblock),
	227:  uint16(aux_sym_block_repeat1),
	228:  uint16(16),
	229:  uint16(5),
	230:  uint16(1),
	231:  uint16(anon_sym_LT),
	232:  uint16(7),
	233:  uint16(1),
	234:  uint16(anon_sym_LBRACE),
	235:  uint16(9),
	236:  uint16(1),
	237:  uint16(anon_sym_LT_BANG_DASH_DASH),
	238:  uint16(11),
	239:  uint16(1),
	240:  uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	241:  uint16(13),
	242:  uint16(1),
	243:  uint16(anon_sym_LBRACE_POUND),
	244:  uint16(37),
	245:  uint16(1),
	246:  uint16(anon_sym_LT_SLASH),
	247:  uint16(39),
	248:  uint16(1),
	249:  uint16(sym_text),
	250:  uint16(2),
	251:  uint16(1),
	252:  uint16(sym_start_block),
	253:  uint16(9),
	254:  uint16(1),
	255:  uint16(sym_start_tag),
	256:  uint16(11),
	257:  uint16(1),
	258:  uint16(sym_start_component),
	259:  uint16(30),
	260:  uint16(1),
	261:  uint16(sym_self_closing_component),
	262:  uint16(33),
	263:  uint16(1),
	264:  uint16(sym_self_closing_tag),
	265:  uint16(54),
	266:  uint16(1),
	267:  uint16(sym_end_tag),
	268:  uint16(129),
	269:  uint16(1),
	270:  uint16(sym_start_markdown),
	271:  uint16(49),
	272:  uint16(2),
	273:  uint16(sym__public_comment),
	274:  uint16(sym__private_comment),
	275:  uint16(7),
	276:  uint16(7),
	277:  uint16(sym__node),
	278:  uint16(sym_tag),
	279:  uint16(sym_component),
	280:  uint16(sym_block),
	281:  uint16(sym_expression),
	282:  uint16(sym_comment),
	283:  uint16(aux_sym_fragment_repeat1),
	284:  uint16(16),
	285:  uint16(5),
	286:  uint16(1),
	287:  uint16(anon_sym_LT),
	288:  uint16(7),
	289:  uint16(1),
	290:  uint16(anon_sym_LBRACE),
	291:  uint16(9),
	292:  uint16(1),
	293:  uint16(anon_sym_LT_BANG_DASH_DASH),
	294:  uint16(11),
	295:  uint16(1),
	296:  uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	297:  uint16(13),
	298:  uint16(1),
	299:  uint16(anon_sym_LBRACE_POUND),
	300:  uint16(37),
	301:  uint16(1),
	302:  uint16(anon_sym_LT_SLASH),
	303:  uint16(41),
	304:  uint16(1),
	305:  uint16(sym_text),
	306:  uint16(2),
	307:  uint16(1),
	308:  uint16(sym_start_block),
	309:  uint16(9),
	310:  uint16(1),
	311:  uint16(sym_start_tag),
	312:  uint16(11),
	313:  uint16(1),
	314:  uint16(sym_start_component),
	315:  uint16(30),
	316:  uint16(1),
	317:  uint16(sym_self_closing_component),
	318:  uint16(33),
	319:  uint16(1),
	320:  uint16(sym_self_closing_tag),
	321:  uint16(76),
	322:  uint16(1),
	323:  uint16(sym_end_tag),
	324:  uint16(129),
	325:  uint16(1),
	326:  uint16(sym_start_markdown),
	327:  uint16(49),
	328:  uint16(2),
	329:  uint16(sym__public_comment),
	330:  uint16(sym__private_comment),
	331:  uint16(14),
	332:  uint16(7),
	333:  uint16(sym__node),
	334:  uint16(sym_tag),
	335:  uint16(sym_component),
	336:  uint16(sym_block),
	337:  uint16(sym_expression),
	338:  uint16(sym_comment),
	339:  uint16(aux_sym_fragment_repeat1),
	340:  uint16(16),
	341:  uint16(5),
	342:  uint16(1),
	343:  uint16(anon_sym_LT),
	344:  uint16(7),
	345:  uint16(1),
	346:  uint16(anon_sym_LBRACE),
	347:  uint16(9),
	348:  uint16(1),
	349:  uint16(anon_sym_LT_BANG_DASH_DASH),
	350:  uint16(11),
	351:  uint16(1),
	352:  uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	353:  uint16(13),
	354:  uint16(1),
	355:  uint16(anon_sym_LBRACE_POUND),
	356:  uint16(41),
	357:  uint16(1),
	358:  uint16(sym_text),
	359:  uint16(43),
	360:  uint16(1),
	361:  uint16(anon_sym_LT_SLASH),
	362:  uint16(2),
	363:  uint16(1),
	364:  uint16(sym_start_block),
	365:  uint16(9),
	366:  uint16(1),
	367:  uint16(sym_start_tag),
	368:  uint16(11),
	369:  uint16(1),
	370:  uint16(sym_start_component),
	371:  uint16(30),
	372:  uint16(1),
	373:  uint16(sym_self_closing_component),
	374:  uint16(31),
	375:  uint16(1),
	376:  uint16(sym_end_tag),
	377:  uint16(33),
	378:  uint16(1),
	379:  uint16(sym_self_closing_tag),
	380:  uint16(129),
	381:  uint16(1),
	382:  uint16(sym_start_markdown),
	383:  uint16(49),
	384:  uint16(2),
	385:  uint16(sym__public_comment),
	386:  uint16(sym__private_comment),
	387:  uint16(14),
	388:  uint16(7),
	389:  uint16(sym__node),
	390:  uint16(sym_tag),
	391:  uint16(sym_component),
	392:  uint16(sym_block),
	393:  uint16(sym_expression),
	394:  uint16(sym_comment),
	395:  uint16(aux_sym_fragment_repeat1),
	396:  uint16(16),
	397:  uint16(5),
	398:  uint16(1),
	399:  uint16(anon_sym_LT),
	400:  uint16(7),
	401:  uint16(1),
	402:  uint16(anon_sym_LBRACE),
	403:  uint16(9),
	404:  uint16(1),
	405:  uint16(anon_sym_LT_BANG_DASH_DASH),
	406:  uint16(11),
	407:  uint16(1),
	408:  uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	409:  uint16(13),
	410:  uint16(1),
	411:  uint16(anon_sym_LBRACE_POUND),
	412:  uint16(43),
	413:  uint16(1),
	414:  uint16(anon_sym_LT_SLASH),
	415:  uint16(45),
	416:  uint16(1),
	417:  uint16(sym_text),
	418:  uint16(2),
	419:  uint16(1),
	420:  uint16(sym_start_block),
	421:  uint16(9),
	422:  uint16(1),
	423:  uint16(sym_start_tag),
	424:  uint16(11),
	425:  uint16(1),
	426:  uint16(sym_start_component),
	427:  uint16(30),
	428:  uint16(1),
	429:  uint16(sym_self_closing_component),
	430:  uint16(32),
	431:  uint16(1),
	432:  uint16(sym_end_tag),
	433:  uint16(33),
	434:  uint16(1),
	435:  uint16(sym_self_closing_tag),
	436:  uint16(129),
	437:  uint16(1),
	438:  uint16(sym_start_markdown),
	439:  uint16(49),
	440:  uint16(2),
	441:  uint16(sym__public_comment),
	442:  uint16(sym__private_comment),
	443:  uint16(8),
	444:  uint16(7),
	445:  uint16(sym__node),
	446:  uint16(sym_tag),
	447:  uint16(sym_component),
	448:  uint16(sym_block),
	449:  uint16(sym_expression),
	450:  uint16(sym_comment),
	451:  uint16(aux_sym_fragment_repeat1),
	452:  uint16(15),
	453:  uint16(47),
	454:  uint16(1),
	455:  uint16(anon_sym_LT),
	456:  uint16(50),
	457:  uint16(1),
	458:  uint16(anon_sym_LBRACE),
	459:  uint16(53),
	460:  uint16(1),
	461:  uint16(anon_sym_LT_BANG_DASH_DASH),
	462:  uint16(56),
	463:  uint16(1),
	464:  uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	465:  uint16(59),
	466:  uint16(1),
	467:  uint16(anon_sym_LBRACE_POUND),
	468:  uint16(62),
	469:  uint16(1),
	470:  uint16(anon_sym_LBRACE_SLASH),
	471:  uint16(64),
	472:  uint16(1),
	473:  uint16(sym_text),
	474:  uint16(5),
	475:  uint16(1),
	476:  uint16(sym_start_block),
	477:  uint16(6),
	478:  uint16(1),
	479:  uint16(sym_start_tag),
	480:  uint16(15),
	481:  uint16(1),
	482:  uint16(sym_start_component),
	483:  uint16(61),
	484:  uint16(1),
	485:  uint16(sym_self_closing_component),
	486:  uint16(63),
	487:  uint16(1),
	488:  uint16(sym_self_closing_tag),
	489:  uint16(152),
	490:  uint16(1),
	491:  uint16(sym_start_markdown),
	492:  uint16(56),
	493:  uint16(2),
	494:  uint16(sym__public_comment),
	495:  uint16(sym__private_comment),
	496:  uint16(10),
	497:  uint16(8),
	498:  uint16(sym__node),
	499:  uint16(sym_tag),
	500:  uint16(sym_component),
	501:  uint16(sym_block),
	502:  uint16(sym_expression),
	503:  uint16(sym_comment),
	504:  uint16(sym_subblock),
	505:  uint16(aux_sym_block_repeat1),
	506:  uint16(16),
	507:  uint16(5),
	508:  uint16(1),
	509:  uint16(anon_sym_LT),
	510:  uint16(7),
	511:  uint16(1),
	512:  uint16(anon_sym_LBRACE),
	513:  uint16(9),
	514:  uint16(1),
	515:  uint16(anon_sym_LT_BANG_DASH_DASH),
	516:  uint16(11),
	517:  uint16(1),
	518:  uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	519:  uint16(13),
	520:  uint16(1),
	521:  uint16(anon_sym_LBRACE_POUND),
	522:  uint16(67),
	523:  uint16(1),
	524:  uint16(anon_sym_LT_SLASH),
	525:  uint16(69),
	526:  uint16(1),
	527:  uint16(sym_text),
	528:  uint16(2),
	529:  uint16(1),
	530:  uint16(sym_start_block),
	531:  uint16(9),
	532:  uint16(1),
	533:  uint16(sym_start_tag),
	534:  uint16(11),
	535:  uint16(1),
	536:  uint16(sym_start_component),
	537:  uint16(30),
	538:  uint16(1),
	539:  uint16(sym_self_closing_component),
	540:  uint16(33),
	541:  uint16(1),
	542:  uint16(sym_self_closing_tag),
	543:  uint16(35),
	544:  uint16(1),
	545:  uint16(sym_end_component),
	546:  uint16(129),
	547:  uint16(1),
	548:  uint16(sym_start_markdown),
	549:  uint16(49),
	550:  uint16(2),
	551:  uint16(sym__public_comment),
	552:  uint16(sym__private_comment),
	553:  uint16(12),
	554:  uint16(7),
	555:  uint16(sym__node),
	556:  uint16(sym_tag),
	557:  uint16(sym_component),
	558:  uint16(sym_block),
	559:  uint16(sym_expression),
	560:  uint16(sym_comment),
	561:  uint16(aux_sym_fragment_repeat1),
	562:  uint16(16),
	563:  uint16(5),
	564:  uint16(1),
	565:  uint16(anon_sym_LT),
	566:  uint16(7),
	567:  uint16(1),
	568:  uint16(anon_sym_LBRACE),
	569:  uint16(9),
	570:  uint16(1),
	571:  uint16(anon_sym_LT_BANG_DASH_DASH),
	572:  uint16(11),
	573:  uint16(1),
	574:  uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	575:  uint16(13),
	576:  uint16(1),
	577:  uint16(anon_sym_LBRACE_POUND),
	578:  uint16(41),
	579:  uint16(1),
	580:  uint16(sym_text),
	581:  uint16(67),
	582:  uint16(1),
	583:  uint16(anon_sym_LT_SLASH),
	584:  uint16(2),
	585:  uint16(1),
	586:  uint16(sym_start_block),
	587:  uint16(9),
	588:  uint16(1),
	589:  uint16(sym_start_tag),
	590:  uint16(11),
	591:  uint16(1),
	592:  uint16(sym_start_component),
	593:  uint16(30),
	594:  uint16(1),
	595:  uint16(sym_self_closing_component),
	596:  uint16(33),
	597:  uint16(1),
	598:  uint16(sym_self_closing_tag),
	599:  uint16(44),
	600:  uint16(1),
	601:  uint16(sym_end_component),
	602:  uint16(129),
	603:  uint16(1),
	604:  uint16(sym_start_markdown),
	605:  uint16(49),
	606:  uint16(2),
	607:  uint16(sym__public_comment),
	608:  uint16(sym__private_comment),
	609:  uint16(14),
	610:  uint16(7),
	611:  uint16(sym__node),
	612:  uint16(sym_tag),
	613:  uint16(sym_component),
	614:  uint16(sym_block),
	615:  uint16(sym_expression),
	616:  uint16(sym_comment),
	617:  uint16(aux_sym_fragment_repeat1),
	618:  uint16(16),
	619:  uint16(5),
	620:  uint16(1),
	621:  uint16(anon_sym_LT),
	622:  uint16(7),
	623:  uint16(1),
	624:  uint16(anon_sym_LBRACE),
	625:  uint16(9),
	626:  uint16(1),
	627:  uint16(anon_sym_LT_BANG_DASH_DASH),
	628:  uint16(11),
	629:  uint16(1),
	630:  uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	631:  uint16(13),
	632:  uint16(1),
	633:  uint16(anon_sym_LBRACE_POUND),
	634:  uint16(41),
	635:  uint16(1),
	636:  uint16(sym_text),
	637:  uint16(71),
	638:  uint16(1),
	639:  uint16(anon_sym_LT_SLASH),
	640:  uint16(2),
	641:  uint16(1),
	642:  uint16(sym_start_block),
	643:  uint16(9),
	644:  uint16(1),
	645:  uint16(sym_start_tag),
	646:  uint16(11),
	647:  uint16(1),
	648:  uint16(sym_start_component),
	649:  uint16(30),
	650:  uint16(1),
	651:  uint16(sym_self_closing_component),
	652:  uint16(33),
	653:  uint16(1),
	654:  uint16(sym_self_closing_tag),
	655:  uint16(79),
	656:  uint16(1),
	657:  uint16(sym_end_component),
	658:  uint16(129),
	659:  uint16(1),
	660:  uint16(sym_start_markdown),
	661:  uint16(49),
	662:  uint16(2),
	663:  uint16(sym__public_comment),
	664:  uint16(sym__private_comment),
	665:  uint16(14),
	666:  uint16(7),
	667:  uint16(sym__node),
	668:  uint16(sym_tag),
	669:  uint16(sym_component),
	670:  uint16(sym_block),
	671:  uint16(sym_expression),
	672:  uint16(sym_comment),
	673:  uint16(aux_sym_fragment_repeat1),
	674:  uint16(15),
	675:  uint16(75),
	676:  uint16(1),
	677:  uint16(anon_sym_LT),
	678:  uint16(78),
	679:  uint16(1),
	680:  uint16(anon_sym_LBRACE),
	681:  uint16(81),
	682:  uint16(1),
	683:  uint16(anon_sym_LT_BANG_DASH_DASH),
	684:  uint16(84),
	685:  uint16(1),
	686:  uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	687:  uint16(87),
	688:  uint16(1),
	689:  uint16(anon_sym_LBRACE_POUND),
	690:  uint16(90),
	691:  uint16(1),
	692:  uint16(sym_text),
	693:  uint16(2),
	694:  uint16(1),
	695:  uint16(sym_start_block),
	696:  uint16(9),
	697:  uint16(1),
	698:  uint16(sym_start_tag),
	699:  uint16(11),
	700:  uint16(1),
	701:  uint16(sym_start_component),
	702:  uint16(30),
	703:  uint16(1),
	704:  uint16(sym_self_closing_component),
	705:  uint16(33),
	706:  uint16(1),
	707:  uint16(sym_self_closing_tag),
	708:  uint16(129),
	709:  uint16(1),
	710:  uint16(sym_start_markdown),
	711:  uint16(73),
	712:  uint16(2),
	714:  uint16(anon_sym_LT_SLASH),
	715:  uint16(49),
	716:  uint16(2),
	717:  uint16(sym__public_comment),
	718:  uint16(sym__private_comment),
	719:  uint16(14),
	720:  uint16(7),
	721:  uint16(sym__node),
	722:  uint16(sym_tag),
	723:  uint16(sym_component),
	724:  uint16(sym_block),
	725:  uint16(sym_expression),
	726:  uint16(sym_comment),
	727:  uint16(aux_sym_fragment_repeat1),
	728:  uint16(16),
	729:  uint16(5),
	730:  uint16(1),
	731:  uint16(anon_sym_LT),
	732:  uint16(7),
	733:  uint16(1),
	734:  uint16(anon_sym_LBRACE),
	735:  uint16(9),
	736:  uint16(1),
	737:  uint16(anon_sym_LT_BANG_DASH_DASH),
	738:  uint16(11),
	739:  uint16(1),
	740:  uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	741:  uint16(13),
	742:  uint16(1),
	743:  uint16(anon_sym_LBRACE_POUND),
	744:  uint16(71),
	745:  uint16(1),
	746:  uint16(anon_sym_LT_SLASH),
	747:  uint16(93),
	748:  uint16(1),
	749:  uint16(sym_text),
	750:  uint16(2),
	751:  uint16(1),
	752:  uint16(sym_start_block),
	753:  uint16(9),
	754:  uint16(1),
	755:  uint16(sym_start_tag),
	756:  uint16(11),
	757:  uint16(1),
	758:  uint16(sym_start_component),
	759:  uint16(30),
	760:  uint16(1),
	761:  uint16(sym_self_closing_component),
	762:  uint16(33),
	763:  uint16(1),
	764:  uint16(sym_self_closing_tag),
	765:  uint16(68),
	766:  uint16(1),
	767:  uint16(sym_end_component),
	768:  uint16(129),
	769:  uint16(1),
	770:  uint16(sym_start_markdown),
	771:  uint16(49),
	772:  uint16(2),
	773:  uint16(sym__public_comment),
	774:  uint16(sym__private_comment),
	775:  uint16(13),
	776:  uint16(7),
	777:  uint16(sym__node),
	778:  uint16(sym_tag),
	779:  uint16(sym_component),
	780:  uint16(sym_block),
	781:  uint16(sym_expression),
	782:  uint16(sym_comment),
	783:  uint16(aux_sym_fragment_repeat1),
	784:  uint16(15),
	785:  uint16(5),
	786:  uint16(1),
	787:  uint16(anon_sym_LT),
	788:  uint16(7),
	789:  uint16(1),
	790:  uint16(anon_sym_LBRACE),
	791:  uint16(9),
	792:  uint16(1),
	793:  uint16(anon_sym_LT_BANG_DASH_DASH),
	794:  uint16(11),
	795:  uint16(1),
	796:  uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	797:  uint16(13),
	798:  uint16(1),
	799:  uint16(anon_sym_LBRACE_POUND),
	800:  uint16(41),
	801:  uint16(1),
	802:  uint16(sym_text),
	803:  uint16(95),
	804:  uint16(1),
	806:  uint16(2),
	807:  uint16(1),
	808:  uint16(sym_start_block),
	809:  uint16(9),
	810:  uint16(1),
	811:  uint16(sym_start_tag),
	812:  uint16(11),
	813:  uint16(1),
	814:  uint16(sym_start_component),
	815:  uint16(30),
	816:  uint16(1),
	817:  uint16(sym_self_closing_component),
	818:  uint16(33),
	819:  uint16(1),
	820:  uint16(sym_self_closing_tag),
	821:  uint16(129),
	822:  uint16(1),
	823:  uint16(sym_start_markdown),
	824:  uint16(49),
	825:  uint16(2),
	826:  uint16(sym__public_comment),
	827:  uint16(sym__private_comment),
	828:  uint16(14),
	829:  uint16(7),
	830:  uint16(sym__node),
	831:  uint16(sym_tag),
	832:  uint16(sym_component),
	833:  uint16(sym_block),
	834:  uint16(sym_expression),
	835:  uint16(sym_comment),
	836:  uint16(aux_sym_fragment_repeat1),
	837:  uint16(2),
	838:  uint16(134),
	839:  uint16(1),
	840:  uint16(sym_directive_name),
	841:  uint16(97),
	842:  uint16(18),
	843:  uint16(anon_sym_if),
	844:  uint16(anon_sym_show),
	845:  uint16(anon_sym_let),
	846:  uint16(anon_sym_args),
	847:  uint16(anon_sym_values),
	848:  uint16(anon_sym_hook),
	849:  uint16(anon_sym_on_DASHclick),
	850:  uint16(anon_sym_on_DASHcapture_DASHclick),
	851:  uint16(anon_sym_on_DASHblur),
	852:  uint16(anon_sym_on_DASHfocus),
	853:  uint16(anon_sym_on_DASHchange),
	854:  uint16(anon_sym_on_DASHsubmit),
	855:  uint16(anon_sym_on_DASHkeydown),
	856:  uint16(anon_sym_on_DASHkeyup),
	857:  uint16(anon_sym_on_DASHwindow_DASHfocus),
	858:  uint16(anon_sym_on_DASHwindow_DASHblur),
	859:  uint16(anon_sym_on_DASHwindow_DASHkeydown),
	860:  uint16(anon_sym_on_DASHwindow_DASHkeyup),
	861:  uint16(6),
	862:  uint16(99),
	863:  uint16(1),
	864:  uint16(anon_sym_GT),
	865:  uint16(101),
	866:  uint16(1),
	867:  uint16(anon_sym_SLASH_GT),
	868:  uint16(103),
	869:  uint16(1),
	870:  uint16(anon_sym_LBRACE),
	871:  uint16(105),
	872:  uint16(1),
	873:  uint16(anon_sym_COLON),
	874:  uint16(107),
	875:  uint16(1),
	876:  uint16(sym_attribute_name),
	877:  uint16(21),
	878:  uint16(4),
	879:  uint16(sym_expression),
	880:  uint16(sym_attribute),
	881:  uint16(sym_directive),
	882:  uint16(aux_sym_start_markdown_repeat1),
	883:  uint16(6),
	884:  uint16(103),
	885:  uint16(1),
	886:  uint16(anon_sym_LBRACE),
	887:  uint16(105),
	888:  uint16(1),
	889:  uint16(anon_sym_COLON),
	890:  uint16(107),
	891:  uint16(1),
	892:  uint16(sym_attribute_name),
	893:  uint16(109),
	894:  uint16(1),
	895:  uint16(anon_sym_GT),
	896:  uint16(111),
	897:  uint16(1),
	898:  uint16(anon_sym_SLASH_GT),
	899:  uint16(26),
	900:  uint16(4),
	901:  uint16(sym_expression),
	902:  uint16(sym_attribute),
	903:  uint16(sym_directive),
	904:  uint16(aux_sym_start_markdown_repeat1),
	905:  uint16(6),
	906:  uint16(103),
	907:  uint16(1),
	908:  uint16(anon_sym_LBRACE),
	909:  uint16(105),
	910:  uint16(1),
	911:  uint16(anon_sym_COLON),
	912:  uint16(107),
	913:  uint16(1),
	914:  uint16(sym_attribute_name),
	915:  uint16(113),
	916:  uint16(1),
	917:  uint16(anon_sym_GT),
	918:  uint16(115),
	919:  uint16(1),
	920:  uint16(anon_sym_SLASH_GT),
	921:  uint16(18),
	922:  uint16(4),
	923:  uint16(sym_expression),
	924:  uint16(sym_attribute),
	925:  uint16(sym_directive),
	926:  uint16(aux_sym_start_markdown_repeat1),
	927:  uint16(5),
	928:  uint16(119),
	929:  uint16(1),
	930:  uint16(anon_sym_LBRACE),
	931:  uint16(122),
	932:  uint16(1),
	933:  uint16(anon_sym_COLON),
	934:  uint16(125),
	935:  uint16(1),
	936:  uint16(sym_attribute_name),
	937:  uint16(117),
	938:  uint16(2),
	939:  uint16(anon_sym_GT),
	940:  uint16(anon_sym_SLASH_GT),
	941:  uint16(21),
	942:  uint16(4),
	943:  uint16(sym_expression),
	944:  uint16(sym_attribute),
	945:  uint16(sym_directive),
	946:  uint16(aux_sym_start_markdown_repeat1),
	947:  uint16(6),
	948:  uint16(103),
	949:  uint16(1),
	950:  uint16(anon_sym_LBRACE),
	951:  uint16(105),
	952:  uint16(1),
	953:  uint16(anon_sym_COLON),
	954:  uint16(107),
	955:  uint16(1),
	956:  uint16(sym_attribute_name),
	957:  uint16(109),
	958:  uint16(1),
	959:  uint16(anon_sym_GT),
	960:  uint16(128),
	961:  uint16(1),
	962:  uint16(anon_sym_SLASH_GT),
	963:  uint16(28),
	964:  uint16(4),
	965:  uint16(sym_expression),
	966:  uint16(sym_attribute),
	967:  uint16(sym_directive),
	968:  uint16(aux_sym_start_markdown_repeat1),
	969:  uint16(2),
	970:  uint16(132),
	971:  uint16(3),
	972:  uint16(anon_sym_LT),
	973:  uint16(anon_sym_LBRACE),
	974:  uint16(sym_text),
	975:  uint16(130),
	976:  uint16(6),
	978:  uint16(anon_sym_LT_SLASH),
	979:  uint16(anon_sym_LT_BANG_DASH_DASH),
	980:  uint16(anon_sym_DASH_DASH_GT),
	981:  uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	982:  uint16(anon_sym_LBRACE_POUND),
	983:  uint16(2),
	984:  uint16(136),
	985:  uint16(3),
	986:  uint16(anon_sym_LT),
	987:  uint16(anon_sym_LBRACE),
	988:  uint16(sym_text),
	989:  uint16(134),
	990:  uint16(6),
	992:  uint16(anon_sym_LT_SLASH),
	993:  uint16(anon_sym_LT_BANG_DASH_DASH),
	994:  uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	995:  uint16(anon_sym_DASH_DASH_RBRACE),
	996:  uint16(anon_sym_LBRACE_POUND),
	997:  uint16(6),
	998:  uint16(99),
	999:  uint16(1),
	1000: uint16(anon_sym_GT),
	1001: uint16(103),
	1002: uint16(1),
	1003: uint16(anon_sym_LBRACE),
	1004: uint16(105),
	1005: uint16(1),
	1006: uint16(anon_sym_COLON),
	1007: uint16(107),
	1008: uint16(1),
	1009: uint16(sym_attribute_name),
	1010: uint16(138),
	1011: uint16(1),
	1012: uint16(anon_sym_SLASH_GT),
	1013: uint16(21),
	1014: uint16(4),
	1015: uint16(sym_expression),
	1016: uint16(sym_attribute),
	1017: uint16(sym_directive),
	1018: uint16(aux_sym_start_markdown_repeat1),
	1019: uint16(6),
	1020: uint16(103),
	1021: uint16(1),
	1022: uint16(anon_sym_LBRACE),
	1023: uint16(105),
	1024: uint16(1),
	1025: uint16(anon_sym_COLON),
	1026: uint16(107),
	1027: uint16(1),
	1028: uint16(sym_attribute_name),
	1029: uint16(140),
	1030: uint16(1),
	1031: uint16(anon_sym_GT),
	1032: uint16(142),
	1033: uint16(1),
	1034: uint16(anon_sym_SLASH_GT),
	1035: uint16(21),
	1036: uint16(4),
	1037: uint16(sym_expression),
	1038: uint16(sym_attribute),
	1039: uint16(sym_directive),
	1040: uint16(aux_sym_start_markdown_repeat1),
	1041: uint16(5),
	1042: uint16(146),
	1043: uint16(1),
	1044: uint16(anon_sym_else),
	1045: uint16(86),
	1046: uint16(1),
	1047: uint16(sym_block_name),
	1048: uint16(87),
	1049: uint16(1),
	1050: uint16(sym_subblock_name),
	1051: uint16(148),
	1052: uint16(2),
	1053: uint16(anon_sym_elseif),
	1054: uint16(anon_sym_match),
	1055: uint16(144),
	1056: uint16(4),
	1057: uint16(anon_sym_if),
	1058: uint16(anon_sym_unless),
	1059: uint16(anon_sym_for),
	1060: uint16(anon_sym_case),
	1061: uint16(6),
	1062: uint16(103),
	1063: uint16(1),
	1064: uint16(anon_sym_LBRACE),
	1065: uint16(105),
	1066: uint16(1),
	1067: uint16(anon_sym_COLON),
	1068: uint16(107),
	1069: uint16(1),
	1070: uint16(sym_attribute_name),
	1071: uint16(140),
	1072: uint16(1),
	1073: uint16(anon_sym_GT),
	1074: uint16(150),
	1075: uint16(1),
	1076: uint16(anon_sym_SLASH_GT),
	1077: uint16(21),
	1078: uint16(4),
	1079: uint16(sym_expression),
	1080: uint16(sym_attribute),
	1081: uint16(sym_directive),
	1082: uint16(aux_sym_start_markdown_repeat1),
	1083: uint16(6),
	1084: uint16(103),
	1085: uint16(1),
	1086: uint16(anon_sym_LBRACE),
	1087: uint16(105),
	1088: uint16(1),
	1089: uint16(anon_sym_COLON),
	1090: uint16(107),
	1091: uint16(1),
	1092: uint16(sym_attribute_name),
	1093: uint16(113),
	1094: uint16(1),
	1095: uint16(anon_sym_GT),
	1096: uint16(152),
	1097: uint16(1),
	1098: uint16(anon_sym_SLASH_GT),
	1099: uint16(25),
	1100: uint16(4),
	1101: uint16(sym_expression),
	1102: uint16(sym_attribute),
	1103: uint16(sym_directive),
	1104: uint16(aux_sym_start_markdown_repeat1),
	1105: uint16(2),
	1106: uint16(156),
	1107: uint16(2),
	1108: uint16(anon_sym_LT),
	1109: uint16(anon_sym_LBRACE),
	1110: uint16(154),
	1111: uint16(6),
	1113: uint16(anon_sym_LT_SLASH),
	1114: uint16(anon_sym_LT_BANG_DASH_DASH),
	1115: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1116: uint16(anon_sym_LBRACE_POUND),
	1117: uint16(sym_text),
	1118: uint16(2),
	1119: uint16(160),
	1120: uint16(2),
	1121: uint16(anon_sym_LT),
	1122: uint16(anon_sym_LBRACE),
	1123: uint16(158),
	1124: uint16(6),
	1126: uint16(anon_sym_LT_SLASH),
	1127: uint16(anon_sym_LT_BANG_DASH_DASH),
	1128: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1129: uint16(anon_sym_LBRACE_POUND),
	1130: uint16(sym_text),
	1131: uint16(2),
	1132: uint16(164),
	1133: uint16(2),
	1134: uint16(anon_sym_LT),
	1135: uint16(anon_sym_LBRACE),
	1136: uint16(162),
	1137: uint16(6),
	1139: uint16(anon_sym_LT_SLASH),
	1140: uint16(anon_sym_LT_BANG_DASH_DASH),
	1141: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1142: uint16(anon_sym_LBRACE_POUND),
	1143: uint16(sym_text),
	1144: uint16(2),
	1145: uint16(168),
	1146: uint16(2),
	1147: uint16(anon_sym_LT),
	1148: uint16(anon_sym_LBRACE),
	1149: uint16(166),
	1150: uint16(6),
	1152: uint16(anon_sym_LT_SLASH),
	1153: uint16(anon_sym_LT_BANG_DASH_DASH),
	1154: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1155: uint16(anon_sym_LBRACE_POUND),
	1156: uint16(sym_text),
	1157: uint16(2),
	1158: uint16(172),
	1159: uint16(2),
	1160: uint16(anon_sym_LT),
	1161: uint16(anon_sym_LBRACE),
	1162: uint16(170),
	1163: uint16(6),
	1165: uint16(anon_sym_LT_SLASH),
	1166: uint16(anon_sym_LT_BANG_DASH_DASH),
	1167: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1168: uint16(anon_sym_LBRACE_POUND),
	1169: uint16(sym_text),
	1170: uint16(2),
	1171: uint16(176),
	1172: uint16(2),
	1173: uint16(anon_sym_LT),
	1174: uint16(anon_sym_LBRACE),
	1175: uint16(174),
	1176: uint16(6),
	1178: uint16(anon_sym_LT_SLASH),
	1179: uint16(anon_sym_LT_BANG_DASH_DASH),
	1180: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1181: uint16(anon_sym_LBRACE_POUND),
	1182: uint16(sym_text),
	1183: uint16(2),
	1184: uint16(180),
	1185: uint16(2),
	1186: uint16(anon_sym_LT),
	1187: uint16(anon_sym_LBRACE),
	1188: uint16(178),
	1189: uint16(6),
	1191: uint16(anon_sym_LT_SLASH),
	1192: uint16(anon_sym_LT_BANG_DASH_DASH),
	1193: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1194: uint16(anon_sym_LBRACE_POUND),
	1195: uint16(sym_text),
	1196: uint16(2),
	1197: uint16(184),
	1198: uint16(2),
	1199: uint16(anon_sym_LT),
	1200: uint16(anon_sym_LBRACE),
	1201: uint16(182),
	1202: uint16(6),
	1204: uint16(anon_sym_LT_SLASH),
	1205: uint16(anon_sym_LT_BANG_DASH_DASH),
	1206: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1207: uint16(anon_sym_LBRACE_POUND),
	1208: uint16(sym_text),
	1209: uint16(2),
	1210: uint16(188),
	1211: uint16(2),
	1212: uint16(anon_sym_LT),
	1213: uint16(anon_sym_LBRACE),
	1214: uint16(186),
	1215: uint16(6),
	1217: uint16(anon_sym_LT_SLASH),
	1218: uint16(anon_sym_LT_BANG_DASH_DASH),
	1219: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1220: uint16(anon_sym_LBRACE_POUND),
	1221: uint16(sym_text),
	1222: uint16(2),
	1223: uint16(192),
	1224: uint16(2),
	1225: uint16(anon_sym_LT),
	1226: uint16(anon_sym_LBRACE),
	1227: uint16(190),
	1228: uint16(6),
	1230: uint16(anon_sym_LT_SLASH),
	1231: uint16(anon_sym_LT_BANG_DASH_DASH),
	1232: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1233: uint16(anon_sym_LBRACE_POUND),
	1234: uint16(sym_text),
	1235: uint16(2),
	1236: uint16(196),
	1237: uint16(2),
	1238: uint16(anon_sym_LT),
	1239: uint16(anon_sym_LBRACE),
	1240: uint16(194),
	1241: uint16(6),
	1243: uint16(anon_sym_LT_SLASH),
	1244: uint16(anon_sym_LT_BANG_DASH_DASH),
	1245: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1246: uint16(anon_sym_LBRACE_POUND),
	1247: uint16(sym_text),
	1248: uint16(2),
	1249: uint16(200),
	1250: uint16(2),
	1251: uint16(anon_sym_LT),
	1252: uint16(anon_sym_LBRACE),
	1253: uint16(198),
	1254: uint16(6),
	1256: uint16(anon_sym_LT_SLASH),
	1257: uint16(anon_sym_LT_BANG_DASH_DASH),
	1258: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1259: uint16(anon_sym_LBRACE_POUND),
	1260: uint16(sym_text),
	1261: uint16(2),
	1262: uint16(204),
	1263: uint16(2),
	1264: uint16(anon_sym_LT),
	1265: uint16(anon_sym_LBRACE),
	1266: uint16(202),
	1267: uint16(6),
	1269: uint16(anon_sym_LT_SLASH),
	1270: uint16(anon_sym_LT_BANG_DASH_DASH),
	1271: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1272: uint16(anon_sym_LBRACE_POUND),
	1273: uint16(sym_text),
	1274: uint16(2),
	1275: uint16(208),
	1276: uint16(2),
	1277: uint16(anon_sym_LT),
	1278: uint16(anon_sym_LBRACE),
	1279: uint16(206),
	1280: uint16(6),
	1282: uint16(anon_sym_LT_SLASH),
	1283: uint16(anon_sym_LT_BANG_DASH_DASH),
	1284: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1285: uint16(anon_sym_LBRACE_POUND),
	1286: uint16(sym_text),
	1287: uint16(2),
	1288: uint16(212),
	1289: uint16(2),
	1290: uint16(anon_sym_LT),
	1291: uint16(anon_sym_LBRACE),
	1292: uint16(210),
	1293: uint16(6),
	1295: uint16(anon_sym_LT_SLASH),
	1296: uint16(anon_sym_LT_BANG_DASH_DASH),
	1297: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1298: uint16(anon_sym_LBRACE_POUND),
	1299: uint16(sym_text),
	1300: uint16(5),
	1301: uint16(103),
	1302: uint16(1),
	1303: uint16(anon_sym_LBRACE),
	1304: uint16(105),
	1305: uint16(1),
	1306: uint16(anon_sym_COLON),
	1307: uint16(107),
	1308: uint16(1),
	1309: uint16(sym_attribute_name),
	1310: uint16(214),
	1311: uint16(1),
	1312: uint16(anon_sym_GT),
	1313: uint16(21),
	1314: uint16(4),
	1315: uint16(sym_expression),
	1316: uint16(sym_attribute),
	1317: uint16(sym_directive),
	1318: uint16(aux_sym_start_markdown_repeat1),
	1319: uint16(2),
	1320: uint16(218),
	1321: uint16(2),
	1322: uint16(anon_sym_LT),
	1323: uint16(anon_sym_LBRACE),
	1324: uint16(216),
	1325: uint16(6),
	1327: uint16(anon_sym_LT_SLASH),
	1328: uint16(anon_sym_LT_BANG_DASH_DASH),
	1329: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1330: uint16(anon_sym_LBRACE_POUND),
	1331: uint16(sym_text),
	1332: uint16(2),
	1333: uint16(222),
	1334: uint16(2),
	1335: uint16(anon_sym_LT),
	1336: uint16(anon_sym_LBRACE),
	1337: uint16(220),
	1338: uint16(6),
	1340: uint16(anon_sym_LT_SLASH),
	1341: uint16(anon_sym_LT_BANG_DASH_DASH),
	1342: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1343: uint16(anon_sym_LBRACE_POUND),
	1344: uint16(sym_text),
	1345: uint16(5),
	1346: uint16(103),
	1347: uint16(1),
	1348: uint16(anon_sym_LBRACE),
	1349: uint16(105),
	1350: uint16(1),
	1351: uint16(anon_sym_COLON),
	1352: uint16(107),
	1353: uint16(1),
	1354: uint16(sym_attribute_name),
	1355: uint16(224),
	1356: uint16(1),
	1357: uint16(anon_sym_GT),
	1358: uint16(45),
	1359: uint16(4),
	1360: uint16(sym_expression),
	1361: uint16(sym_attribute),
	1362: uint16(sym_directive),
	1363: uint16(aux_sym_start_markdown_repeat1),
	1364: uint16(2),
	1365: uint16(228),
	1366: uint16(2),
	1367: uint16(anon_sym_LT),
	1368: uint16(anon_sym_LBRACE),
	1369: uint16(226),
	1370: uint16(6),
	1372: uint16(anon_sym_LT_SLASH),
	1373: uint16(anon_sym_LT_BANG_DASH_DASH),
	1374: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1375: uint16(anon_sym_LBRACE_POUND),
	1376: uint16(sym_text),
	1377: uint16(2),
	1378: uint16(232),
	1379: uint16(2),
	1380: uint16(anon_sym_LT),
	1381: uint16(anon_sym_LBRACE),
	1382: uint16(230),
	1383: uint16(6),
	1385: uint16(anon_sym_LT_SLASH),
	1386: uint16(anon_sym_LT_BANG_DASH_DASH),
	1387: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1388: uint16(anon_sym_LBRACE_POUND),
	1389: uint16(sym_text),
	1390: uint16(2),
	1391: uint16(234),
	1392: uint16(2),
	1393: uint16(anon_sym_LT),
	1394: uint16(anon_sym_LBRACE),
	1395: uint16(236),
	1396: uint16(5),
	1397: uint16(anon_sym_LT_BANG_DASH_DASH),
	1398: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1399: uint16(anon_sym_LBRACE_POUND),
	1400: uint16(anon_sym_LBRACE_SLASH),
	1401: uint16(sym_text),
	1402: uint16(2),
	1403: uint16(238),
	1404: uint16(2),
	1405: uint16(anon_sym_LT),
	1406: uint16(anon_sym_LBRACE),
	1407: uint16(240),
	1408: uint16(5),
	1409: uint16(anon_sym_LT_BANG_DASH_DASH),
	1410: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1411: uint16(anon_sym_LBRACE_POUND),
	1412: uint16(anon_sym_LBRACE_SLASH),
	1413: uint16(sym_text),
	1414: uint16(4),
	1415: uint16(242),
	1416: uint16(1),
	1417: uint16(anon_sym_LBRACE),
	1418: uint16(146),
	1419: uint16(1),
	1420: uint16(sym_expression_value),
	1421: uint16(246),
	1422: uint16(2),
	1423: uint16(aux_sym_expression_value_token1),
	1424: uint16(anon_sym_LBRACE_RBRACE),
	1425: uint16(244),
	1426: uint16(3),
	1427: uint16(anon_sym_EQ),
	1428: uint16(anon_sym_DOT_DOT_DOT),
	1429: uint16(anon_sym_CARET),
	1430: uint16(2),
	1431: uint16(164),
	1432: uint16(2),
	1433: uint16(anon_sym_LT),
	1434: uint16(anon_sym_LBRACE),
	1435: uint16(162),
	1436: uint16(5),
	1437: uint16(anon_sym_LT_BANG_DASH_DASH),
	1438: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1439: uint16(anon_sym_LBRACE_POUND),
	1440: uint16(anon_sym_LBRACE_SLASH),
	1441: uint16(sym_text),
	1442: uint16(2),
	1443: uint16(248),
	1444: uint16(2),
	1445: uint16(anon_sym_LT),
	1446: uint16(anon_sym_LBRACE),
	1447: uint16(250),
	1448: uint16(5),
	1449: uint16(anon_sym_LT_BANG_DASH_DASH),
	1450: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1451: uint16(anon_sym_LBRACE_POUND),
	1452: uint16(anon_sym_LBRACE_SLASH),
	1453: uint16(sym_text),
	1454: uint16(2),
	1455: uint16(228),
	1456: uint16(2),
	1457: uint16(anon_sym_LT),
	1458: uint16(anon_sym_LBRACE),
	1459: uint16(226),
	1460: uint16(5),
	1461: uint16(anon_sym_LT_BANG_DASH_DASH),
	1462: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1463: uint16(anon_sym_LBRACE_POUND),
	1464: uint16(anon_sym_LBRACE_SLASH),
	1465: uint16(sym_text),
	1466: uint16(2),
	1467: uint16(252),
	1468: uint16(2),
	1469: uint16(anon_sym_LT),
	1470: uint16(anon_sym_LBRACE),
	1471: uint16(254),
	1472: uint16(5),
	1473: uint16(anon_sym_LT_SLASH),
	1474: uint16(anon_sym_LT_BANG_DASH_DASH),
	1475: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1476: uint16(anon_sym_LBRACE_POUND),
	1477: uint16(sym_text),
	1478: uint16(2),
	1479: uint16(256),
	1480: uint16(2),
	1481: uint16(anon_sym_LT),
	1482: uint16(anon_sym_LBRACE),
	1483: uint16(258),
	1484: uint16(5),
	1485: uint16(anon_sym_LT_SLASH),
	1486: uint16(anon_sym_LT_BANG_DASH_DASH),
	1487: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1488: uint16(anon_sym_LBRACE_POUND),
	1489: uint16(sym_text),
	1490: uint16(4),
	1491: uint16(242),
	1492: uint16(1),
	1493: uint16(anon_sym_LBRACE),
	1494: uint16(130),
	1495: uint16(1),
	1496: uint16(sym_expression_value),
	1497: uint16(246),
	1498: uint16(2),
	1499: uint16(aux_sym_expression_value_token1),
	1500: uint16(anon_sym_LBRACE_RBRACE),
	1501: uint16(260),
	1502: uint16(3),
	1503: uint16(anon_sym_EQ),
	1504: uint16(anon_sym_DOT_DOT_DOT),
	1505: uint16(anon_sym_CARET),
	1506: uint16(4),
	1507: uint16(242),
	1508: uint16(1),
	1509: uint16(anon_sym_LBRACE),
	1510: uint16(127),
	1511: uint16(1),
	1512: uint16(sym_expression_value),
	1513: uint16(246),
	1514: uint16(2),
	1515: uint16(aux_sym_expression_value_token1),
	1516: uint16(anon_sym_LBRACE_RBRACE),
	1517: uint16(262),
	1518: uint16(3),
	1519: uint16(anon_sym_EQ),
	1520: uint16(anon_sym_DOT_DOT_DOT),
	1521: uint16(anon_sym_CARET),
	1522: uint16(2),
	1523: uint16(156),
	1524: uint16(2),
	1525: uint16(anon_sym_LT),
	1526: uint16(anon_sym_LBRACE),
	1527: uint16(154),
	1528: uint16(5),
	1529: uint16(anon_sym_LT_BANG_DASH_DASH),
	1530: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1531: uint16(anon_sym_LBRACE_POUND),
	1532: uint16(anon_sym_LBRACE_SLASH),
	1533: uint16(sym_text),
	1534: uint16(2),
	1535: uint16(264),
	1536: uint16(2),
	1537: uint16(anon_sym_LT),
	1538: uint16(anon_sym_LBRACE),
	1539: uint16(266),
	1540: uint16(5),
	1541: uint16(anon_sym_LT_BANG_DASH_DASH),
	1542: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1543: uint16(anon_sym_LBRACE_POUND),
	1544: uint16(anon_sym_LBRACE_SLASH),
	1545: uint16(sym_text),
	1546: uint16(2),
	1547: uint16(168),
	1548: uint16(2),
	1549: uint16(anon_sym_LT),
	1550: uint16(anon_sym_LBRACE),
	1551: uint16(166),
	1552: uint16(5),
	1553: uint16(anon_sym_LT_BANG_DASH_DASH),
	1554: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1555: uint16(anon_sym_LBRACE_POUND),
	1556: uint16(anon_sym_LBRACE_SLASH),
	1557: uint16(sym_text),
	1558: uint16(2),
	1559: uint16(192),
	1560: uint16(2),
	1561: uint16(anon_sym_LT),
	1562: uint16(anon_sym_LBRACE),
	1563: uint16(190),
	1564: uint16(5),
	1565: uint16(anon_sym_LT_BANG_DASH_DASH),
	1566: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1567: uint16(anon_sym_LBRACE_POUND),
	1568: uint16(anon_sym_LBRACE_SLASH),
	1569: uint16(sym_text),
	1570: uint16(2),
	1571: uint16(218),
	1572: uint16(2),
	1573: uint16(anon_sym_LT),
	1574: uint16(anon_sym_LBRACE),
	1575: uint16(216),
	1576: uint16(5),
	1577: uint16(anon_sym_LT_BANG_DASH_DASH),
	1578: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1579: uint16(anon_sym_LBRACE_POUND),
	1580: uint16(anon_sym_LBRACE_SLASH),
	1581: uint16(sym_text),
	1582: uint16(2),
	1583: uint16(208),
	1584: uint16(2),
	1585: uint16(anon_sym_LT),
	1586: uint16(anon_sym_LBRACE),
	1587: uint16(206),
	1588: uint16(5),
	1589: uint16(anon_sym_LT_BANG_DASH_DASH),
	1590: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1591: uint16(anon_sym_LBRACE_POUND),
	1592: uint16(anon_sym_LBRACE_SLASH),
	1593: uint16(sym_text),
	1594: uint16(2),
	1595: uint16(204),
	1596: uint16(2),
	1597: uint16(anon_sym_LT),
	1598: uint16(anon_sym_LBRACE),
	1599: uint16(202),
	1600: uint16(5),
	1601: uint16(anon_sym_LT_BANG_DASH_DASH),
	1602: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1603: uint16(anon_sym_LBRACE_POUND),
	1604: uint16(anon_sym_LBRACE_SLASH),
	1605: uint16(sym_text),
	1606: uint16(2),
	1607: uint16(176),
	1608: uint16(2),
	1609: uint16(anon_sym_LT),
	1610: uint16(anon_sym_LBRACE),
	1611: uint16(174),
	1612: uint16(5),
	1613: uint16(anon_sym_LT_BANG_DASH_DASH),
	1614: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1615: uint16(anon_sym_LBRACE_POUND),
	1616: uint16(anon_sym_LBRACE_SLASH),
	1617: uint16(sym_text),
	1618: uint16(2),
	1619: uint16(200),
	1620: uint16(2),
	1621: uint16(anon_sym_LT),
	1622: uint16(anon_sym_LBRACE),
	1623: uint16(198),
	1624: uint16(5),
	1625: uint16(anon_sym_LT_BANG_DASH_DASH),
	1626: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1627: uint16(anon_sym_LBRACE_POUND),
	1628: uint16(anon_sym_LBRACE_SLASH),
	1629: uint16(sym_text),
	1630: uint16(2),
	1631: uint16(196),
	1632: uint16(2),
	1633: uint16(anon_sym_LT),
	1634: uint16(anon_sym_LBRACE),
	1635: uint16(194),
	1636: uint16(5),
	1637: uint16(anon_sym_LT_BANG_DASH_DASH),
	1638: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1639: uint16(anon_sym_LBRACE_POUND),
	1640: uint16(anon_sym_LBRACE_SLASH),
	1641: uint16(sym_text),
	1642: uint16(2),
	1643: uint16(184),
	1644: uint16(2),
	1645: uint16(anon_sym_LT),
	1646: uint16(anon_sym_LBRACE),
	1647: uint16(182),
	1648: uint16(5),
	1649: uint16(anon_sym_LT_BANG_DASH_DASH),
	1650: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1651: uint16(anon_sym_LBRACE_POUND),
	1652: uint16(anon_sym_LBRACE_SLASH),
	1653: uint16(sym_text),
	1654: uint16(2),
	1655: uint16(222),
	1656: uint16(2),
	1657: uint16(anon_sym_LT),
	1658: uint16(anon_sym_LBRACE),
	1659: uint16(220),
	1660: uint16(5),
	1661: uint16(anon_sym_LT_BANG_DASH_DASH),
	1662: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1663: uint16(anon_sym_LBRACE_POUND),
	1664: uint16(anon_sym_LBRACE_SLASH),
	1665: uint16(sym_text),
	1666: uint16(2),
	1667: uint16(180),
	1668: uint16(2),
	1669: uint16(anon_sym_LT),
	1670: uint16(anon_sym_LBRACE),
	1671: uint16(178),
	1672: uint16(5),
	1673: uint16(anon_sym_LT_BANG_DASH_DASH),
	1674: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1675: uint16(anon_sym_LBRACE_POUND),
	1676: uint16(anon_sym_LBRACE_SLASH),
	1677: uint16(sym_text),
	1678: uint16(2),
	1679: uint16(172),
	1680: uint16(2),
	1681: uint16(anon_sym_LT),
	1682: uint16(anon_sym_LBRACE),
	1683: uint16(170),
	1684: uint16(5),
	1685: uint16(anon_sym_LT_BANG_DASH_DASH),
	1686: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1687: uint16(anon_sym_LBRACE_POUND),
	1688: uint16(anon_sym_LBRACE_SLASH),
	1689: uint16(sym_text),
	1690: uint16(2),
	1691: uint16(268),
	1692: uint16(2),
	1693: uint16(anon_sym_LT),
	1694: uint16(anon_sym_LBRACE),
	1695: uint16(270),
	1696: uint16(5),
	1697: uint16(anon_sym_LT_SLASH),
	1698: uint16(anon_sym_LT_BANG_DASH_DASH),
	1699: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1700: uint16(anon_sym_LBRACE_POUND),
	1701: uint16(sym_text),
	1702: uint16(2),
	1703: uint16(160),
	1704: uint16(2),
	1705: uint16(anon_sym_LT),
	1706: uint16(anon_sym_LBRACE),
	1707: uint16(158),
	1708: uint16(5),
	1709: uint16(anon_sym_LT_BANG_DASH_DASH),
	1710: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1711: uint16(anon_sym_LBRACE_POUND),
	1712: uint16(anon_sym_LBRACE_SLASH),
	1713: uint16(sym_text),
	1714: uint16(2),
	1715: uint16(272),
	1716: uint16(2),
	1717: uint16(anon_sym_LT),
	1718: uint16(anon_sym_LBRACE),
	1719: uint16(274),
	1720: uint16(5),
	1721: uint16(anon_sym_LT_SLASH),
	1722: uint16(anon_sym_LT_BANG_DASH_DASH),
	1723: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1724: uint16(anon_sym_LBRACE_POUND),
	1725: uint16(sym_text),
	1726: uint16(2),
	1727: uint16(232),
	1728: uint16(2),
	1729: uint16(anon_sym_LT),
	1730: uint16(anon_sym_LBRACE),
	1731: uint16(230),
	1732: uint16(5),
	1733: uint16(anon_sym_LT_BANG_DASH_DASH),
	1734: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1735: uint16(anon_sym_LBRACE_POUND),
	1736: uint16(anon_sym_LBRACE_SLASH),
	1737: uint16(sym_text),
	1738: uint16(2),
	1739: uint16(212),
	1740: uint16(2),
	1741: uint16(anon_sym_LT),
	1742: uint16(anon_sym_LBRACE),
	1743: uint16(210),
	1744: uint16(5),
	1745: uint16(anon_sym_LT_BANG_DASH_DASH),
	1746: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1747: uint16(anon_sym_LBRACE_POUND),
	1748: uint16(anon_sym_LBRACE_SLASH),
	1749: uint16(sym_text),
	1750: uint16(2),
	1751: uint16(136),
	1752: uint16(2),
	1753: uint16(anon_sym_LT),
	1754: uint16(anon_sym_LBRACE),
	1755: uint16(134),
	1756: uint16(5),
	1757: uint16(anon_sym_LT_BANG_DASH_DASH),
	1758: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1759: uint16(anon_sym_LBRACE_POUND),
	1760: uint16(anon_sym_LBRACE_SLASH),
	1761: uint16(sym_text),
	1762: uint16(2),
	1763: uint16(132),
	1764: uint16(2),
	1765: uint16(anon_sym_LT),
	1766: uint16(anon_sym_LBRACE),
	1767: uint16(130),
	1768: uint16(5),
	1769: uint16(anon_sym_LT_BANG_DASH_DASH),
	1770: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1771: uint16(anon_sym_LBRACE_POUND),
	1772: uint16(anon_sym_LBRACE_SLASH),
	1773: uint16(sym_text),
	1774: uint16(2),
	1775: uint16(188),
	1776: uint16(2),
	1777: uint16(anon_sym_LT),
	1778: uint16(anon_sym_LBRACE),
	1779: uint16(186),
	1780: uint16(5),
	1781: uint16(anon_sym_LT_BANG_DASH_DASH),
	1782: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1783: uint16(anon_sym_LBRACE_POUND),
	1784: uint16(anon_sym_LBRACE_SLASH),
	1785: uint16(sym_text),
	1786: uint16(5),
	1787: uint16(103),
	1788: uint16(1),
	1789: uint16(anon_sym_LBRACE),
	1790: uint16(276),
	1791: uint16(1),
	1792: uint16(anon_sym_SQUOTE),
	1793: uint16(278),
	1794: uint16(1),
	1795: uint16(anon_sym_DQUOTE),
	1796: uint16(280),
	1797: uint16(1),
	1798: uint16(sym_attribute_value),
	1799: uint16(92),
	1800: uint16(2),
	1801: uint16(sym_expression),
	1802: uint16(sym_quoted_attribute_value),
	1803: uint16(5),
	1804: uint16(103),
	1805: uint16(1),
	1806: uint16(anon_sym_LBRACE),
	1807: uint16(276),
	1808: uint16(1),
	1809: uint16(anon_sym_SQUOTE),
	1810: uint16(278),
	1811: uint16(1),
	1812: uint16(anon_sym_DQUOTE),
	1813: uint16(282),
	1814: uint16(1),
	1815: uint16(sym_attribute_value),
	1816: uint16(94),
	1817: uint16(2),
	1818: uint16(sym_expression),
	1819: uint16(sym_quoted_attribute_value),
	1820: uint16(2),
	1821: uint16(286),
	1822: uint16(1),
	1823: uint16(anon_sym_EQ),
	1824: uint16(284),
	1825: uint16(5),
	1826: uint16(anon_sym_GT),
	1827: uint16(anon_sym_SLASH_GT),
	1828: uint16(anon_sym_LBRACE),
	1829: uint16(anon_sym_COLON),
	1830: uint16(sym_attribute_name),
	1831: uint16(5),
	1832: uint16(242),
	1833: uint16(1),
	1834: uint16(anon_sym_LBRACE),
	1835: uint16(246),
	1836: uint16(1),
	1837: uint16(anon_sym_LBRACE_RBRACE),
	1838: uint16(288),
	1839: uint16(1),
	1840: uint16(anon_sym_RBRACE),
	1841: uint16(290),
	1842: uint16(1),
	1843: uint16(aux_sym_expression_value_token1),
	1844: uint16(137),
	1845: uint16(1),
	1846: uint16(sym_expression_value),
	1847: uint16(5),
	1848: uint16(242),
	1849: uint16(1),
	1850: uint16(anon_sym_LBRACE),
	1851: uint16(246),
	1852: uint16(1),
	1853: uint16(anon_sym_LBRACE_RBRACE),
	1854: uint16(290),
	1855: uint16(1),
	1856: uint16(aux_sym_expression_value_token1),
	1857: uint16(292),
	1858: uint16(1),
	1859: uint16(anon_sym_RBRACE),
	1860: uint16(150),
	1861: uint16(1),
	1862: uint16(sym_expression_value),
	1863: uint16(1),
	1864: uint16(186),
	1865: uint16(5),
	1866: uint16(anon_sym_GT),
	1867: uint16(anon_sym_SLASH_GT),
	1868: uint16(anon_sym_LBRACE),
	1869: uint16(anon_sym_COLON),
	1870: uint16(sym_attribute_name),
	1871: uint16(1),
	1872: uint16(294),
	1873: uint16(5),
	1874: uint16(anon_sym_GT),
	1875: uint16(anon_sym_SLASH_GT),
	1876: uint16(anon_sym_LBRACE),
	1877: uint16(anon_sym_COLON),
	1878: uint16(sym_attribute_name),
	1879: uint16(1),
	1880: uint16(194),
	1881: uint16(5),
	1882: uint16(anon_sym_GT),
	1883: uint16(anon_sym_SLASH_GT),
	1884: uint16(anon_sym_LBRACE),
	1885: uint16(anon_sym_COLON),
	1886: uint16(sym_attribute_name),
	1887: uint16(2),
	1888: uint16(86),
	1889: uint16(1),
	1890: uint16(sym_block_name),
	1891: uint16(144),
	1892: uint16(4),
	1893: uint16(anon_sym_if),
	1894: uint16(anon_sym_unless),
	1895: uint16(anon_sym_for),
	1896: uint16(anon_sym_case),
	1897: uint16(1),
	1898: uint16(296),
	1899: uint16(5),
	1900: uint16(anon_sym_GT),
	1901: uint16(anon_sym_SLASH_GT),
	1902: uint16(anon_sym_LBRACE),
	1903: uint16(anon_sym_COLON),
	1904: uint16(sym_attribute_name),
	1905: uint16(2),
	1906: uint16(144),
	1907: uint16(1),
	1908: uint16(sym_block_name),
	1909: uint16(298),
	1910: uint16(4),
	1911: uint16(anon_sym_if),
	1912: uint16(anon_sym_unless),
	1913: uint16(anon_sym_for),
	1914: uint16(anon_sym_case),
	1915: uint16(1),
	1916: uint16(300),
	1917: uint16(5),
	1918: uint16(anon_sym_GT),
	1919: uint16(anon_sym_SLASH_GT),
	1920: uint16(anon_sym_LBRACE),
	1921: uint16(anon_sym_COLON),
	1922: uint16(sym_attribute_name),
	1923: uint16(1),
	1924: uint16(302),
	1925: uint16(5),
	1926: uint16(anon_sym_GT),
	1927: uint16(anon_sym_SLASH_GT),
	1928: uint16(anon_sym_LBRACE),
	1929: uint16(anon_sym_COLON),
	1930: uint16(sym_attribute_name),
	1931: uint16(2),
	1932: uint16(123),
	1933: uint16(1),
	1934: uint16(sym_block_name),
	1935: uint16(298),
	1936: uint16(4),
	1937: uint16(anon_sym_if),
	1938: uint16(anon_sym_unless),
	1939: uint16(anon_sym_for),
	1940: uint16(anon_sym_case),
	1941: uint16(2),
	1942: uint16(306),
	1943: uint16(1),
	1944: uint16(aux_sym_expression_value_token1),
	1945: uint16(304),
	1946: uint16(3),
	1947: uint16(anon_sym_LBRACE),
	1948: uint16(anon_sym_RBRACE),
	1949: uint16(anon_sym_LBRACE_RBRACE),
	1950: uint16(4),
	1951: uint16(308),
	1952: uint16(1),
	1953: uint16(aux_sym__public_comment_token1),
	1954: uint16(310),
	1955: uint16(1),
	1956: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	1957: uint16(111),
	1958: uint16(1),
	1959: uint16(aux_sym__public_comment_repeat1),
	1960: uint16(148),
	1961: uint16(1),
	1962: uint16(sym__private_comment),
	1963: uint16(4),
	1964: uint16(242),
	1965: uint16(1),
	1966: uint16(anon_sym_LBRACE),
	1967: uint16(246),
	1968: uint16(1),
	1969: uint16(anon_sym_LBRACE_RBRACE),
	1970: uint16(290),
	1971: uint16(1),
	1972: uint16(aux_sym_expression_value_token1),
	1973: uint16(149),
	1974: uint16(1),
	1975: uint16(sym_expression_value),
	1976: uint16(4),
	1977: uint16(242),
	1978: uint16(1),
	1979: uint16(anon_sym_LBRACE),
	1980: uint16(246),
	1981: uint16(1),
	1982: uint16(anon_sym_LBRACE_RBRACE),
	1983: uint16(290),
	1984: uint16(1),
	1985: uint16(aux_sym_expression_value_token1),
	1986: uint16(156),
	1987: uint16(1),
	1988: uint16(sym_expression_value),
	1989: uint16(2),
	1990: uint16(314),
	1991: uint16(1),
	1992: uint16(aux_sym_expression_value_token1),
	1993: uint16(312),
	1994: uint16(3),
	1995: uint16(anon_sym_LBRACE),
	1996: uint16(anon_sym_RBRACE),
	1997: uint16(anon_sym_LBRACE_RBRACE),
	1998: uint16(4),
	1999: uint16(242),
	2000: uint16(1),
	2001: uint16(anon_sym_LBRACE),
	2002: uint16(246),
	2003: uint16(1),
	2004: uint16(anon_sym_LBRACE_RBRACE),
	2005: uint16(290),
	2006: uint16(1),
	2007: uint16(aux_sym_expression_value_token1),
	2008: uint16(147),
	2009: uint16(1),
	2010: uint16(sym_expression_value),
	2011: uint16(4),
	2012: uint16(242),
	2013: uint16(1),
	2014: uint16(anon_sym_LBRACE),
	2015: uint16(246),
	2016: uint16(1),
	2017: uint16(anon_sym_LBRACE_RBRACE),
	2018: uint16(290),
	2019: uint16(1),
	2020: uint16(aux_sym_expression_value_token1),
	2021: uint16(141),
	2022: uint16(1),
	2023: uint16(sym_expression_value),
	2024: uint16(4),
	2025: uint16(316),
	2026: uint16(1),
	2027: uint16(anon_sym_LT_BANG_DASH_DASH),
	2028: uint16(318),
	2029: uint16(1),
	2030: uint16(aux_sym__public_comment_token1),
	2031: uint16(108),
	2032: uint16(1),
	2033: uint16(aux_sym__public_comment_repeat1),
	2034: uint16(139),
	2035: uint16(1),
	2036: uint16(sym__public_comment),
	2037: uint16(4),
	2038: uint16(308),
	2039: uint16(1),
	2040: uint16(aux_sym__public_comment_token1),
	2041: uint16(310),
	2042: uint16(1),
	2043: uint16(anon_sym_LBRACE_BANG_DASH_DASH),
	2044: uint16(113),
	2045: uint16(1),
	2046: uint16(aux_sym__public_comment_repeat1),
	2047: uint16(133),
	2048: uint16(1),
	2049: uint16(sym__private_comment),
	2050: uint16(4),
	2051: uint16(316),
	2052: uint16(1),
	2053: uint16(anon_sym_LT_BANG_DASH_DASH),
	2054: uint16(318),
	2055: uint16(1),
	2056: uint16(aux_sym__public_comment_token1),
	2057: uint16(114),
	2058: uint16(1),
	2059: uint16(aux_sym__public_comment_repeat1),
	2060: uint16(131),
	2061: uint16(1),
	2062: uint16(sym__public_comment),
	2063: uint16(3),
	2064: uint16(320),
	2065: uint16(1),
	2066: uint16(anon_sym_POUNDMarkdown),
	2067: uint16(322),
	2068: uint16(1),
	2069: uint16(sym_tag_name),
	2070: uint16(324),
	2071: uint16(1),
	2072: uint16(sym_component_name),
	2073: uint16(3),
	2074: uint16(318),
	2075: uint16(1),
	2076: uint16(aux_sym__public_comment_token1),
	2077: uint16(326),
	2078: uint16(1),
	2079: uint16(anon_sym_DASH_DASH_GT),
	2080: uint16(109),
	2081: uint16(1),
	2082: uint16(aux_sym__public_comment_repeat1),
	2083: uint16(3),
	2084: uint16(328),
	2085: uint16(1),
	2086: uint16(aux_sym__public_comment_token1),
	2087: uint16(331),
	2088: uint16(1),
	2089: uint16(anon_sym_DASH_DASH_GT),
	2090: uint16(109),
	2091: uint16(1),
	2092: uint16(aux_sym__public_comment_repeat1),
	2093: uint16(3),
	2094: uint16(331),
	2095: uint16(1),
	2096: uint16(anon_sym_DASH_DASH_RBRACE),
	2097: uint16(333),
	2098: uint16(1),
	2099: uint16(aux_sym__public_comment_token1),
	2100: uint16(110),
	2101: uint16(1),
	2102: uint16(aux_sym__public_comment_repeat1),
	2103: uint16(3),
	2104: uint16(308),
	2105: uint16(1),
	2106: uint16(aux_sym__public_comment_token1),
	2107: uint16(336),
	2108: uint16(1),
	2109: uint16(anon_sym_DASH_DASH_RBRACE),
	2110: uint16(110),
	2111: uint16(1),
	2112: uint16(aux_sym__public_comment_repeat1),
	2113: uint16(3),
	2114: uint16(320),
	2115: uint16(1),
	2116: uint16(anon_sym_POUNDMarkdown),
	2117: uint16(338),
	2118: uint16(1),
	2119: uint16(sym_tag_name),
	2120: uint16(340),
	2121: uint16(1),
	2122: uint16(sym_component_name),
	2123: uint16(3),
	2124: uint16(308),
	2125: uint16(1),
	2126: uint16(aux_sym__public_comment_token1),
	2127: uint16(342),
	2128: uint16(1),
	2129: uint16(anon_sym_DASH_DASH_RBRACE),
	2130: uint16(110),
	2131: uint16(1),
	2132: uint16(aux_sym__public_comment_repeat1),
	2133: uint16(3),
	2134: uint16(318),
	2135: uint16(1),
	2136: uint16(aux_sym__public_comment_token1),
	2137: uint16(344),
	2138: uint16(1),
	2139: uint16(anon_sym_DASH_DASH_GT),
	2140: uint16(109),
	2141: uint16(1),
	2142: uint16(aux_sym__public_comment_repeat1),
	2143: uint16(1),
	2144: uint16(346),
	2145: uint16(2),
	2146: uint16(aux_sym__public_comment_token1),
	2147: uint16(anon_sym_DASH_DASH_RBRACE),
	2148: uint16(1),
	2149: uint16(346),
	2150: uint16(2),
	2151: uint16(aux_sym__public_comment_token1),
	2152: uint16(anon_sym_DASH_DASH_GT),
	2153: uint16(2),
	2154: uint16(348),
	2155: uint16(1),
	2156: uint16(anon_sym_LT_SLASH),
	2157: uint16(79),
	2158: uint16(1),
	2159: uint16(sym_end_markdown),
	2160: uint16(2),
	2161: uint16(350),
	2162: uint16(1),
	2163: uint16(anon_sym_LT_SLASH),
	2164: uint16(44),
	2165: uint16(1),
	2166: uint16(sym_end_markdown),
	2167: uint16(2),
	2168: uint16(352),
	2169: uint16(1),
	2170: uint16(anon_sym_DQUOTE),
	2171: uint16(354),
	2172: uint16(1),
	2173: uint16(aux_sym_quoted_attribute_value_token2),
	2174: uint16(2),
	2175: uint16(352),
	2176: uint16(1),
	2177: uint16(anon_sym_SQUOTE),
	2178: uint16(356),
	2179: uint16(1),
	2180: uint16(aux_sym_quoted_attribute_value_token1),
	2181: uint16(1),
	2182: uint16(358),
	2183: uint16(1),
	2184: uint16(sym_tag_name),
	2185: uint16(1),
	2186: uint16(360),
	2187: uint16(1),
	2188: uint16(anon_sym_GT),
	2189: uint16(1),
	2190: uint16(362),
	2191: uint16(1),
	2192: uint16(anon_sym_RBRACE),
	2193: uint16(1),
	2194: uint16(364),
	2195: uint16(1),
	2196: uint16(anon_sym_GT),
	2197: uint16(1),
	2198: uint16(366),
	2199: uint16(1),
	2200: uint16(anon_sym_GT),
	2201: uint16(1),
	2202: uint16(368),
	2203: uint16(1),
	2204: uint16(anon_sym_POUNDMarkdown),
	2205: uint16(1),
	2206: uint16(370),
	2207: uint16(1),
	2208: uint16(anon_sym_RBRACE),
	2209: uint16(1),
	2210: uint16(372),
	2211: uint16(1),
	2212: uint16(anon_sym_RBRACE),
	2213: uint16(1),
	2214: uint16(374),
	2215: uint16(1),
	2216: uint16(sym_text),
	2217: uint16(1),
	2218: uint16(376),
	2219: uint16(1),
	2220: uint16(anon_sym_RBRACE),
	2221: uint16(1),
	2222: uint16(378),
	2223: uint16(1),
	2224: uint16(anon_sym_DASH_DASH_GT),
	2225: uint16(1),
	2226: uint16(380),
	2227: uint16(1),
	2228: uint16(anon_sym_SQUOTE),
	2229: uint16(1),
	2230: uint16(382),
	2231: uint16(1),
	2232: uint16(anon_sym_DASH_DASH_RBRACE),
	2233: uint16(1),
	2234: uint16(384),
	2235: uint16(1),
	2236: uint16(anon_sym_EQ),
	2237: uint16(1),
	2238: uint16(386),
	2239: uint16(1),
	2240: uint16(sym_text),
	2241: uint16(1),
	2242: uint16(388),
	2243: uint16(1),
	2245: uint16(1),
	2246: uint16(390),
	2247: uint16(1),
	2248: uint16(anon_sym_RBRACE),
	2249: uint16(1),
	2250: uint16(392),
	2251: uint16(1),
	2252: uint16(anon_sym_RBRACE),
	2253: uint16(1),
	2254: uint16(394),
	2255: uint16(1),
	2256: uint16(anon_sym_DASH_DASH_GT),
	2257: uint16(1),
	2258: uint16(396),
	2259: uint16(1),
	2260: uint16(anon_sym_EQ),
	2261: uint16(1),
	2262: uint16(398),
	2263: uint16(1),
	2264: uint16(anon_sym_RBRACE),
	2265: uint16(1),
	2266: uint16(400),
	2267: uint16(1),
	2268: uint16(anon_sym_GT),
	2269: uint16(1),
	2270: uint16(402),
	2271: uint16(1),
	2272: uint16(anon_sym_GT),
	2273: uint16(1),
	2274: uint16(404),
	2275: uint16(1),
	2276: uint16(anon_sym_RBRACE),
	2277: uint16(1),
	2278: uint16(406),
	2279: uint16(1),
	2280: uint16(anon_sym_GT),
	2281: uint16(1),
	2282: uint16(408),
	2283: uint16(1),
	2284: uint16(anon_sym_RBRACE),
	2285: uint16(1),
	2286: uint16(410),
	2287: uint16(1),
	2288: uint16(anon_sym_RBRACE),
	2289: uint16(1),
	2290: uint16(412),
	2291: uint16(1),
	2292: uint16(anon_sym_DASH_DASH_RBRACE),
	2293: uint16(1),
	2294: uint16(414),
	2295: uint16(1),
	2296: uint16(anon_sym_RBRACE),
	2297: uint16(1),
	2298: uint16(416),
	2299: uint16(1),
	2300: uint16(anon_sym_RBRACE),
	2301: uint16(1),
	2302: uint16(418),
	2303: uint16(1),
	2304: uint16(sym_component_name),
	2305: uint16(1),
	2306: uint16(420),
	2307: uint16(1),
	2308: uint16(sym_text),
	2309: uint16(1),
	2310: uint16(306),
	2311: uint16(1),
	2312: uint16(anon_sym_RBRACE),
	2313: uint16(1),
	2314: uint16(422),
	2315: uint16(1),
	2316: uint16(sym_tag_name),
	2317: uint16(1),
	2318: uint16(424),
	2319: uint16(1),
	2320: uint16(sym_component_name),
	2321: uint16(1),
	2322: uint16(426),
	2323: uint16(1),
	2324: uint16(anon_sym_RBRACE),
	2325: uint16(1),
	2326: uint16(428),
	2327: uint16(1),
	2328: uint16(anon_sym_POUNDMarkdown),
	2329: uint16(1),
	2330: uint16(430),
	2331: uint16(1),
	2332: uint16(sym_text),
	2333: uint16(1),
	2334: uint16(380),
	2335: uint16(1),
	2336: uint16(anon_sym_DQUOTE),
}

var ts_small_parse_table_map = [158]uint32_t{
	1:   uint32(57),
	2:   uint32(114),
	3:   uint32(171),
	4:   uint32(228),
	5:   uint32(284),
	6:   uint32(340),
	7:   uint32(396),
	8:   uint32(452),
	9:   uint32(506),
	10:  uint32(562),
	11:  uint32(618),
	12:  uint32(674),
	13:  uint32(728),
	14:  uint32(784),
	15:  uint32(837),
	16:  uint32(861),
	17:  uint32(883),
	18:  uint32(905),
	19:  uint32(927),
	20:  uint32(947),
	21:  uint32(969),
	22:  uint32(983),
	23:  uint32(997),
	24:  uint32(1019),
	25:  uint32(1041),
	26:  uint32(1061),
	27:  uint32(1083),
	28:  uint32(1105),
	29:  uint32(1118),
	30:  uint32(1131),
	31:  uint32(1144),
	32:  uint32(1157),
	33:  uint32(1170),
	34:  uint32(1183),
	35:  uint32(1196),
	36:  uint32(1209),
	37:  uint32(1222),
	38:  uint32(1235),
	39:  uint32(1248),
	40:  uint32(1261),
	41:  uint32(1274),
	42:  uint32(1287),
	43:  uint32(1300),
	44:  uint32(1319),
	45:  uint32(1332),
	46:  uint32(1345),
	47:  uint32(1364),
	48:  uint32(1377),
	49:  uint32(1390),
	50:  uint32(1402),
	51:  uint32(1414),
	52:  uint32(1430),
	53:  uint32(1442),
	54:  uint32(1454),
	55:  uint32(1466),
	56:  uint32(1478),
	57:  uint32(1490),
	58:  uint32(1506),
	59:  uint32(1522),
	60:  uint32(1534),
	61:  uint32(1546),
	62:  uint32(1558),
	63:  uint32(1570),
	64:  uint32(1582),
	65:  uint32(1594),
	66:  uint32(1606),
	67:  uint32(1618),
	68:  uint32(1630),
	69:  uint32(1642),
	70:  uint32(1654),
	71:  uint32(1666),
	72:  uint32(1678),
	73:  uint32(1690),
	74:  uint32(1702),
	75:  uint32(1714),
	76:  uint32(1726),
	77:  uint32(1738),
	78:  uint32(1750),
	79:  uint32(1762),
	80:  uint32(1774),
	81:  uint32(1786),
	82:  uint32(1803),
	83:  uint32(1820),
	84:  uint32(1831),
	85:  uint32(1847),
	86:  uint32(1863),
	87:  uint32(1871),
	88:  uint32(1879),
	89:  uint32(1887),
	90:  uint32(1897),
	91:  uint32(1905),
	92:  uint32(1915),
	93:  uint32(1923),
	94:  uint32(1931),
	95:  uint32(1941),
	96:  uint32(1950),
	97:  uint32(1963),
	98:  uint32(1976),
	99:  uint32(1989),
	100: uint32(1998),
	101: uint32(2011),
	102: uint32(2024),
	103: uint32(2037),
	104: uint32(2050),
	105: uint32(2063),
	106: uint32(2073),
	107: uint32(2083),
	108: uint32(2093),
	109: uint32(2103),
	110: uint32(2113),
	111: uint32(2123),
	112: uint32(2133),
	113: uint32(2143),
	114: uint32(2148),
	115: uint32(2153),
	116: uint32(2160),
	117: uint32(2167),
	118: uint32(2174),
	119: uint32(2181),
	120: uint32(2185),
	121: uint32(2189),
	122: uint32(2193),
	123: uint32(2197),
	124: uint32(2201),
	125: uint32(2205),
	126: uint32(2209),
	127: uint32(2213),
	128: uint32(2217),
	129: uint32(2221),
	130: uint32(2225),
	131: uint32(2229),
	132: uint32(2233),
	133: uint32(2237),
	134: uint32(2241),
	135: uint32(2245),
	136: uint32(2249),
	137: uint32(2253),
	138: uint32(2257),
	139: uint32(2261),
	140: uint32(2265),
	141: uint32(2269),
	142: uint32(2273),
	143: uint32(2277),
	144: uint32(2281),
	145: uint32(2285),
	146: uint32(2289),
	147: uint32(2293),
	148: uint32(2297),
	149: uint32(2301),
	150: uint32(2305),
	151: uint32(2309),
	152: uint32(2313),
	153: uint32(2317),
	154: uint32(2321),
	155: uint32(2325),
	156: uint32(2329),
	157: uint32(2333),
}

var ts_parse_actions = [432]TSParseActionEntry{
	0: {},
	1: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	2: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f uint8_t
		_ [7]byte
	}{f: uint8(TSParseActionTypeRecover)})),
	3: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	4: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token: uint8(TSParseActionTypeReduce),
		Fsymbol:     uint16(sym_fragment),
	})))),
	5: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	6: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(112),
	}})))),
	7: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	8: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(60),
	}})))),
	9: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	10: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(104),
	}})))),
	11: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	12: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(98),
	}})))),
	13: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	14: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(91),
	}})))),
	15: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	16: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(16),
	}})))),
	17: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	18: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(107),
	}})))),
	19: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	20: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(59),
	}})))),
	21: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	22: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(106),
	}})))),
	23: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	24: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(105),
	}})))),
	25: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	26: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(27),
	}})))),
	27: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	28: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(96),
	}})))),
	29: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	30: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(3),
	}})))),
	31: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	32: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(10),
	}})))),
	33: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	34: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(93),
	}})))),
	35: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	36: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(4),
	}})))),
	37: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	38: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(154),
	}})))),
	39: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	40: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(7),
	}})))),
	41: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	42: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(14),
	}})))),
	43: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	44: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(121),
	}})))),
	45: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	46: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(8),
	}})))),
	47: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(2),
	}})),
	48: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_block_repeat1),
	})))),
	49: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(107),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	50: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(2),
	}})),
	51: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_block_repeat1),
	})))),
	52: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(59),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	53: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(2),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	54: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_block_repeat1),
	})))),
	55: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(106),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	56: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(2),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	57: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_block_repeat1),
	})))),
	58: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(105),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	59: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(2),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	60: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_block_repeat1),
	})))),
	61: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(27),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	62: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	63: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_block_repeat1),
	})))),
	64: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(2),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	65: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_block_repeat1),
	})))),
	66: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(10),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	67: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	68: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(151),
	}})))),
	69: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	70: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(12),
	}})))),
	71: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	72: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(155),
	}})))),
	73: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	74: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_fragment_repeat1),
	})))),
	75: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(2),
	}})),
	76: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_fragment_repeat1),
	})))),
	77: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(112),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	78: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(2),
	}})),
	79: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_fragment_repeat1),
	})))),
	80: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(60),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	81: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(2),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	82: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_fragment_repeat1),
	})))),
	83: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(104),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	84: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(2),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	85: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_fragment_repeat1),
	})))),
	86: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(98),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	87: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(2),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	88: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_fragment_repeat1),
	})))),
	89: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(91),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	90: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(2),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	91: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_fragment_repeat1),
	})))),
	92: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(14),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	93: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	94: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(13),
	}})))),
	95: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	96: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_fragment),
	})))),
	97: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	98: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(140),
	}})))),
	99: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	100: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(77),
	}})))),
	101: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	102: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(37),
	}})))),
	103: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	104: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(53),
	}})))),
	105: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	106: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(17),
	}})))),
	107: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	108: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(85),
	}})))),
	109: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	110: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(57),
	}})))),
	111: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	112: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(72),
	}})))),
	113: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	114: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(58),
	}})))),
	115: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	116: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(50),
	}})))),
	117: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	118: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_start_markdown_repeat1),
	})))),
	119: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(2),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	120: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_start_markdown_repeat1),
	})))),
	121: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(53),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	122: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(2),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	123: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_start_markdown_repeat1),
	})))),
	124: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(17),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	125: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(2),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	126: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_start_markdown_repeat1),
	})))),
	127: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(85),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	128: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	129: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(47),
	}})))),
	130: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	131: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(3),
		Fsymbol:        uint16(sym__public_comment),
		Fproduction_id: uint16(1),
	})))),
	132: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	133: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(3),
		Fsymbol:        uint16(sym__public_comment),
		Fproduction_id: uint16(1),
	})))),
	134: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	135: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(3),
		Fsymbol:        uint16(sym__private_comment),
		Fproduction_id: uint16(1),
	})))),
	136: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	137: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(3),
		Fsymbol:        uint16(sym__private_comment),
		Fproduction_id: uint16(1),
	})))),
	138: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	139: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(71),
	}})))),
	140: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	141: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(75),
	}})))),
	142: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	143: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(73),
	}})))),
	144: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	145: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(97),
	}})))),
	146: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	147: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(101),
	}})))),
	148: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	149: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(101),
	}})))),
	150: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	151: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(36),
	}})))),
	152: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	153: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(78),
	}})))),
	154: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	155: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_component),
	})))),
	156: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	157: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_component),
	})))),
	158: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	159: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_tag),
	})))),
	160: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	161: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_tag),
	})))),
	162: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	163: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(sym_tag),
	})))),
	164: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	165: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(sym_tag),
	})))),
	166: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	167: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_tag),
	})))),
	168: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	169: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_tag),
	})))),
	170: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	171: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_block),
	})))),
	172: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	173: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_block),
	})))),
	174: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	175: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(sym_component),
	})))),
	176: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	177: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(sym_component),
	})))),
	178: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	179: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_self_closing_tag),
	})))),
	180: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	181: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_self_closing_tag),
	})))),
	182: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	183: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_self_closing_component),
	})))),
	184: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	185: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_self_closing_component),
	})))),
	186: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	187: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_expression),
	})))),
	188: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	189: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_expression),
	})))),
	190: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	191: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(sym_block),
	})))),
	192: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	193: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(sym_block),
	})))),
	194: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	195: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_expression),
	})))),
	196: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	197: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_expression),
	})))),
	198: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	199: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_end_tag),
	})))),
	200: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	201: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_end_tag),
	})))),
	202: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	203: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_end_component),
	})))),
	204: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	205: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_end_component),
	})))),
	206: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	207: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_end_block),
	})))),
	208: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	209: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_end_block),
	})))),
	210: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	211: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_component),
	})))),
	212: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	213: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_component),
	})))),
	214: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	215: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(135),
	}})))),
	216: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	217: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_end_markdown),
	})))),
	218: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	219: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_end_markdown),
	})))),
	220: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	221: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_self_closing_tag),
	})))),
	222: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	223: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_self_closing_tag),
	})))),
	224: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	225: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(158),
	}})))),
	226: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	227: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_comment),
	})))),
	228: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	229: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_comment),
	})))),
	230: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	231: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_self_closing_component),
	})))),
	232: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	233: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_self_closing_component),
	})))),
	234: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	235: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_start_block),
	})))),
	236: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	237: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_start_block),
	})))),
	238: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	239: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_subblock),
	})))),
	240: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	241: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_subblock),
	})))),
	242: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	243: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(100),
	}})))),
	244: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	245: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(102),
	}})))),
	246: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	247: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(128),
	}})))),
	248: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	249: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_subblock),
	})))),
	250: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	251: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_subblock),
	})))),
	252: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	253: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_start_tag),
	})))),
	254: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	255: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_start_tag),
	})))),
	256: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	257: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_start_component),
	})))),
	258: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	259: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_start_component),
	})))),
	260: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	261: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(103),
	}})))),
	262: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	263: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(99),
	}})))),
	264: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	265: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_start_block),
	})))),
	266: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	267: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_start_block),
	})))),
	268: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	269: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_start_tag),
	})))),
	270: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	271: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_start_tag),
	})))),
	272: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	273: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_start_component),
	})))),
	274: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	275: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_start_component),
	})))),
	276: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	277: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(120),
	}})))),
	278: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	279: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(119),
	}})))),
	280: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	281: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(92),
	}})))),
	282: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	283: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(94),
	}})))),
	284: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	285: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_attribute),
	})))),
	286: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	287: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(83),
	}})))),
	288: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	289: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(62),
	}})))),
	290: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	291: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(128),
	}})))),
	292: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	293: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(52),
	}})))),
	294: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	295: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_quoted_attribute_value),
	})))),
	296: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	297: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_attribute),
	})))),
	298: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	299: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(153),
	}})))),
	300: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	301: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_directive),
	})))),
	302: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	303: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(sym_quoted_attribute_value),
	})))),
	304: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	305: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_block_name),
	})))),
	306: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	307: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_block_name),
	})))),
	308: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	309: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(115),
	}})))),
	310: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	311: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(98),
	}})))),
	312: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	313: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_subblock_name),
	})))),
	314: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	315: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_subblock_name),
	})))),
	316: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	317: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(104),
	}})))),
	318: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	319: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(116),
	}})))),
	320: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	321: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(48),
	}})))),
	322: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	323: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(19),
	}})))),
	324: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	325: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(29),
	}})))),
	326: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	327: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(23),
	}})))),
	328: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(2),
	}})),
	329: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym__public_comment_repeat1),
	})))),
	330: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(116),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	331: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	332: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym__public_comment_repeat1),
	})))),
	333: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(2),
	}})),
	334: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym__public_comment_repeat1),
	})))),
	335: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate:      uint16(115),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	336: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	337: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(24),
	}})))),
	338: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	339: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(22),
	}})))),
	340: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	341: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(20),
	}})))),
	342: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	343: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(80),
	}})))),
	344: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	345: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(81),
	}})))),
	346: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	347: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(aux_sym__public_comment_repeat1),
	})))),
	348: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	349: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(157),
	}})))),
	350: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	351: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(126),
	}})))),
	352: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount: uint8(1),
	}})),
	353: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(95),
	}})))),
	354: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	355: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(159),
	}})))),
	356: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	357: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(132),
	}})))),
	358: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	359: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(125),
	}})))),
	360: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	361: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(46),
	}})))),
	362: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	363: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(43),
	}})))),
	364: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	365: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(42),
	}})))),
	366: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	367: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(41),
	}})))),
	368: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	369: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(122),
	}})))),
	370: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	371: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(38),
	}})))),
	372: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	373: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_expression_value),
	})))),
	374: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	375: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(118),
	}})))),
	376: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	377: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(82),
	}})))),
	378: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	379: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(81),
	}})))),
	380: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	381: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(89),
	}})))),
	382: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	383: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(80),
	}})))),
	384: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	385: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(84),
	}})))),
	386: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	387: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_start_markdown),
	})))),
	388: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	389: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f uint8_t
		_ [7]byte
	}{f: uint8(TSParseActionTypeAccept)})),
	390: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	391: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(51),
	}})))),
	392: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	393: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(3),
		Fsymbol:        uint16(sym_expression_value),
		Fproduction_id: uint16(2),
	})))),
	394: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	395: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(23),
	}})))),
	396: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	397: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_directive_name),
	})))),
	398: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	399: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(70),
	}})))),
	400: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	401: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(69),
	}})))),
	402: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	403: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(67),
	}})))),
	404: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	405: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(66),
	}})))),
	406: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	407: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(65),
	}})))),
	408: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	409: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(88),
	}})))),
	410: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	411: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(90),
	}})))),
	412: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	413: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(24),
	}})))),
	414: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	415: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(40),
	}})))),
	416: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	417: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(55),
	}})))),
	418: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	419: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(124),
	}})))),
	420: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	421: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(117),
	}})))),
	422: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	423: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(142),
	}})))),
	424: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	425: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(143),
	}})))),
	426: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	427: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(138),
	}})))),
	428: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	429: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		f struct {
			Ftype_token uint8_t
			Fstate      TSStateId
			Fextra      uint8
			Frepetition uint8
		}
		_ [2]byte
	}{f: struct {
		Ftype_token uint8_t
		Fstate      TSStateId
		Fextra      uint8
		Frepetition uint8
	}{
		Fstate: uint16(145),
	}})))),
	430: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f struct {
			Fcount    uint8_t
			Freusable uint8
		}
		_ [6]byte
	}{f: struct {
		Fcount    uint8_t
		Freusable uint8
	}{
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	431: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_start_markdown),
	})))),
}

func tree_sitter_surface(tls *libc.TLS) (r uintptr) {
	return uintptr(unsafe.Pointer(&language))
}

var language = TSLanguage{
	Fversion:                   uint32(LANGUAGE_VERSION),
	Fsymbol_count:              uint32(SYMBOL_COUNT),
	Falias_count:               uint32(ALIAS_COUNT),
	Ftoken_count:               uint32(TOKEN_COUNT),
	Fstate_count:               uint32(STATE_COUNT),
	Flarge_state_count:         uint32(LARGE_STATE_COUNT),
	Fproduction_id_count:       uint32(PRODUCTION_ID_COUNT),
	Fmax_alias_sequence_length: uint16(MAX_ALIAS_SEQUENCE_LENGTH),
	Fparse_table:               uintptr(unsafe.Pointer(&ts_parse_table)),
	Fsmall_parse_table:         uintptr(unsafe.Pointer(&ts_small_parse_table)),
	Fsmall_parse_table_map:     uintptr(unsafe.Pointer(&ts_small_parse_table_map)),
	Fparse_actions:             uintptr(unsafe.Pointer(&ts_parse_actions)),
	Fsymbol_names:              uintptr(unsafe.Pointer(&ts_symbol_names)),
	Fsymbol_metadata:           uintptr(unsafe.Pointer(&ts_symbol_metadata)),
	Fpublic_symbol_map:         uintptr(unsafe.Pointer(&ts_symbol_map)),
	Falias_map:                 uintptr(unsafe.Pointer(&ts_non_terminal_alias_map)),
	Falias_sequences:           uintptr(unsafe.Pointer(&ts_alias_sequences)),
	Flex_modes:                 uintptr(unsafe.Pointer(&ts_lex_modes)),
}

func init() {
	p := unsafe.Pointer(&language)
	*(*uintptr)(unsafe.Add(p, 144)) = __ccgo_fp(ts_lex)
}

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

var __ccgo_ts = (*reflect.StringHeader)(unsafe.Pointer(&__ccgo_ts1)).Data

var __ccgo_ts1 = "end\x00<\x00component_name\x00>\x00</\x00/>\x00{\x00=\x00...\x00^\x00}\x00expression_value_token1\x00{}\x00<!--\x00_public_comment_token1\x00-->\x00{!--\x00--}\x00{#\x00if\x00unless\x00for\x00case\x00{/\x00else\x00elseif\x00match\x00:\x00'\x00attribute_value\x00\"\x00tag_name\x00attribute_name\x00show\x00let\x00args\x00values\x00hook\x00on-click\x00on-capture-click\x00on-blur\x00on-focus\x00on-change\x00on-submit\x00on-keydown\x00on-keyup\x00on-window-focus\x00on-window-blur\x00on-window-keydown\x00on-window-keyup\x00text\x00fragment\x00_node\x00tag\x00component\x00block\x00start_markdown\x00end_markdown\x00start_tag\x00end_tag\x00self_closing_tag\x00start_component\x00end_component\x00self_closing_component\x00expression\x00expression_value\x00comment\x00_public_comment\x00_private_comment\x00start_block\x00block_name\x00end_block\x00subblock\x00subblock_name\x00attribute\x00directive\x00quoted_attribute_value\x00directive_name\x00fragment_repeat1\x00block_repeat1\x00start_markdown_repeat1\x00_public_comment_repeat1\x00"
