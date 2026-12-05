// Code generated for windows/arm64 by 'ccgo -ignore-unsupported-alignment -ignore-unsupported-atomic-sizes -ignore-vector-functions --winapi-no-errno -ignore-link-errors -std=gnu11 -O0 -D__extension__= -D__forceinline=static inline -D__attribute__(...)= -D__declspec(x)= -D__cdecl= -D__stdcall= -D__fastcall= -D__thiscall= -D_cdecl= -D__restrict= -D__restrict__= -D__MINGW_EXTENSION= -D_X86INTRIN_H_INCLUDED -D_X86GPRINTRIN_H_INCLUDED -D_IMMINTRIN_H_INCLUDED -D_MMINTRIN_H_INCLUDED -D_XMMINTRIN_H_INCLUDED -D_EMMINTRIN_H_INCLUDED -D_PMMINTRIN_H_INCLUDED -D_MM3DNOW_H_INCLUDED -Dfunc=func_token -Dinterface=interface_token -Dselect=select_token -Dchan=chan_token -Dgo=go_token -Dmap=map_token -Dpackage=package_token -Dtype=type_token -Dvar=var_token -Dimport=import_token -Ddefer=defer_token -Dfallthrough=fallthrough_token -Drange=range_token -I D:\a\ccgo-tree-sitter\ccgo-tree-sitter\third-party\tree-sitter-gn\src -I D:\a\ccgo-tree-sitter\ccgo-tree-sitter\third-party\tree-sitter-gn -I D:\a\ccgo-tree-sitter\ccgo-tree-sitter\third-party -I C:\Users\runneradmin\.cache\workspaced\sources\github\7349d53bdd4ab31f79a3eec0385f924117fa6d06f018e00aadd823c0dcd51ac2\lib\include -I C:\Users\runneradmin\.cache\workspaced\sources\github\7349d53bdd4ab31f79a3eec0385f924117fa6d06f018e00aadd823c0dcd51ac2\lib\src combined.c -o grammar.go', DO NOT EDIT.

//go:build windows && arm64

package grammar_gn

import (
	"reflect"
	"unsafe"

	"modernc.org/libc"
)

var _ reflect.Type
var _ unsafe.Pointer

const ALIAS_COUNT = 0
const EXIT_FAILURE = 1
const EXIT_SUCCESS = 0
const EXTERNAL_TOKEN_COUNT = 1
const FIELD_COUNT = 13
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
const LANGUAGE_VERSION = 14
const LARGE_STATE_COUNT = 11
const MAX_ALIAS_SEQUENCE_LENGTH = 7
const MB_LEN_MAX = 1
const MINGW_HAS_DDK_H = 1
const MINGW_HAS_SECURE_API = 1
const PRODUCTION_ID_COUNT = 8
const PTRDIFF_MAX = "__PTRDIFF_MAX__"
const RAND_MAX = 0x7fff
const SIZE_MAX = "__SIZE_MAX__"
const STATE_COUNT = 228
const SYMBOL_COUNT = 63
const TOKEN_COUNT = 38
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
const _BLANK = 0x40
const _CALL_REPORTFAULT = 0x2
const _CONTROL = 0x20
const _CRTIMP2 = "_CRTIMP"
const _CRTIMP_ALTERNATIVE = "_CRTIMP"
const _CRTIMP_NOIA64 = "_CRTIMP"
const _CRTIMP_PURE = "_CRTIMP"
const _DIGIT = 0x4
const _EMMINTRIN_H_INCLUDED = 1
const _FREEENTRY = 0
const _HEAP_MAXREQ = 0xFFFFFFFFFFFFFFE0
const _HEX = 0x80
const _IMMINTRIN_H_INCLUDED = 1
const _LEADBYTE = 0x8000
const _LOWER = 0x2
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
const _PUNCT = 0x10
const _REPORT_ERRMODE = 3
const _SECURECRT_FILL_BUFFER_PATTERN = 0xFD
const _SPACE = 0x8
const _UPPER = 0x1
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
const isascii1 = "__isascii"
const iscsym = "__iscsym"
const iscsymf = "__iscsymf"
const map1 = "map_token"
const onexit_t = "_onexit_t"
const package1 = "package_token"
const range1 = "range_token"
const select2 = "select_token"
const sys_errlist = "_sys_errlist"
const sys_nerr = "_sys_nerr"
const toascii = "__toascii"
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
	Fprimary_state_ids uintptr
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

type TokenType = int32

const STRING_CONTENT = 0

func advance(tls *libc.TLS, lexer uintptr) {
	(*(*func(*libc.TLS, uintptr, uint8))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fadvance})))(tls, lexer, libc.BoolUint8(false1 != 0))
}

func tree_sitter_gn_external_scanner_create(tls *libc.TLS) (r uintptr) {
	return libc.UintptrFromInt32(0)
}

func tree_sitter_gn_external_scanner_scan(tls *libc.TLS, payload uintptr, lexer uintptr, valid_symbols uintptr) (r uint8) {
	var did_advance uint8
	_ = did_advance
	if *(*uint8)(unsafe.Pointer(valid_symbols + uintptr(STRING_CONTENT))) != 0 {
		did_advance = libc.BoolUint8(false1 != 0)
		for {
			if (*(*func(*libc.TLS, uintptr) uint8)(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Feof})))(tls, lexer) != 0 {
				return libc.BoolUint8(false1 != 0)
			}
			switch (*TSLexer)(unsafe.Pointer(lexer)).Flookahead {
			case int32('\000'):
				return libc.BoolUint8(false1 != 0)
			case int32('\\'):
				(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
				advance(tls, lexer)
				if (*TSLexer)(unsafe.Pointer(lexer)).Flookahead == int32('"') || (*TSLexer)(unsafe.Pointer(lexer)).Flookahead == int32('$') || (*TSLexer)(unsafe.Pointer(lexer)).Flookahead == int32('\\') {
					(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(STRING_CONTENT)
					return did_advance
				}
				did_advance = libc.BoolUint8(true1 != 0)
				advance(tls, lexer)
			case int32('$'):
				(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
				advance(tls, lexer)
				if (*TSLexer)(unsafe.Pointer(lexer)).Flookahead == int32('{') || libc.Xisalpha(tls, (*TSLexer)(unsafe.Pointer(lexer)).Flookahead) != 0 || (*TSLexer)(unsafe.Pointer(lexer)).Flookahead == int32('_') {
					(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(STRING_CONTENT)
					return did_advance
				}
				did_advance = libc.BoolUint8(true1 != 0)
				advance(tls, lexer)
			case int32('"'):
				(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
				(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(STRING_CONTENT)
				return did_advance
			default:
				did_advance = libc.BoolUint8(true1 != 0)
				advance(tls, lexer)
			}
			goto _1
		_1:
		}
	}
	return libc.BoolUint8(false1 != 0)
}

func tree_sitter_gn_external_scanner_serialize(tls *libc.TLS, payload uintptr, buffer uintptr) (r uint32) {
	return uint32(0)
}

func tree_sitter_gn_external_scanner_deserialize(tls *libc.TLS, payload uintptr, buffer uintptr, length uint32) {
}

func tree_sitter_gn_external_scanner_destroy(tls *libc.TLS, payload uintptr) {
}

type ts_symbol_identifiers = int32

const sym_identifier = 1
const anon_sym_import = 2
const anon_sym_LPAREN = 3
const anon_sym_RPAREN = 4
const anon_sym_if = 5
const anon_sym_else = 6
const anon_sym_foreach = 7
const anon_sym_COMMA = 8
const anon_sym_LBRACE = 9
const anon_sym_RBRACE = 10
const anon_sym_EQ = 11
const anon_sym_PLUS_EQ = 12
const anon_sym_DASH_EQ = 13
const anon_sym_BANG = 14
const anon_sym_PLUS = 15
const anon_sym_DASH = 16
const anon_sym_LT = 17
const anon_sym_LT_EQ = 18
const anon_sym_GT = 19
const anon_sym_GT_EQ = 20
const anon_sym_EQ_EQ = 21
const anon_sym_BANG_EQ = 22
const anon_sym_AMP_AMP = 23
const anon_sym_PIPE_PIPE = 24
const anon_sym_LBRACK = 25
const anon_sym_RBRACK = 26
const anon_sym_DOT = 27
const anon_sym_DQUOTE = 28
const sym_escape_sequence = 29
const anon_sym_DOLLAR = 30
const anon_sym_DOLLAR_LBRACE = 31
const sym_integer = 32
const sym_hex = 33
const anon_sym_true = 34
const anon_sym_false = 35
const sym_comment = 36
const sym__string_content = 37
const sym_source_file = 38
const sym_statement = 39
const sym_import_statement = 40
const sym_if_statement = 41
const sym_else_statement = 42
const sym_foreach_statement = 43
const sym_block = 44
const sym_assignment_statement = 45
const sym_expression = 46
const sym_primary_expression = 47
const sym_unary_expression = 48
const sym_binary_expression = 49
const sym_call_expression = 50
const sym_array_access = 51
const sym_scope_access = 52
const sym_parenthesized_expression = 53
const sym_list = 54
const sym_string = 55
const sym_string_content = 56
const sym_expansion = 57
const sym_boolean = 58
const aux_sym_source_file_repeat1 = 59
const aux_sym_if_statement_repeat1 = 60
const aux_sym_call_expression_repeat1 = 61
const aux_sym_string_content_repeat1 = 62

var ts_symbol_names = [63]uintptr{
	0:  __ccgo_ts,
	1:  __ccgo_ts + 4,
	2:  __ccgo_ts + 15,
	3:  __ccgo_ts + 22,
	4:  __ccgo_ts + 24,
	5:  __ccgo_ts + 26,
	6:  __ccgo_ts + 29,
	7:  __ccgo_ts + 34,
	8:  __ccgo_ts + 42,
	9:  __ccgo_ts + 44,
	10: __ccgo_ts + 46,
	11: __ccgo_ts + 48,
	12: __ccgo_ts + 50,
	13: __ccgo_ts + 53,
	14: __ccgo_ts + 56,
	15: __ccgo_ts + 58,
	16: __ccgo_ts + 60,
	17: __ccgo_ts + 62,
	18: __ccgo_ts + 64,
	19: __ccgo_ts + 67,
	20: __ccgo_ts + 69,
	21: __ccgo_ts + 72,
	22: __ccgo_ts + 75,
	23: __ccgo_ts + 78,
	24: __ccgo_ts + 81,
	25: __ccgo_ts + 84,
	26: __ccgo_ts + 86,
	27: __ccgo_ts + 88,
	28: __ccgo_ts + 90,
	29: __ccgo_ts + 92,
	30: __ccgo_ts + 108,
	31: __ccgo_ts + 110,
	32: __ccgo_ts + 113,
	33: __ccgo_ts + 121,
	34: __ccgo_ts + 125,
	35: __ccgo_ts + 130,
	36: __ccgo_ts + 136,
	37: __ccgo_ts + 144,
	38: __ccgo_ts + 160,
	39: __ccgo_ts + 172,
	40: __ccgo_ts + 182,
	41: __ccgo_ts + 199,
	42: __ccgo_ts + 212,
	43: __ccgo_ts + 227,
	44: __ccgo_ts + 245,
	45: __ccgo_ts + 251,
	46: __ccgo_ts + 272,
	47: __ccgo_ts + 283,
	48: __ccgo_ts + 302,
	49: __ccgo_ts + 319,
	50: __ccgo_ts + 337,
	51: __ccgo_ts + 353,
	52: __ccgo_ts + 366,
	53: __ccgo_ts + 379,
	54: __ccgo_ts + 404,
	55: __ccgo_ts + 409,
	56: __ccgo_ts + 416,
	57: __ccgo_ts + 431,
	58: __ccgo_ts + 441,
	59: __ccgo_ts + 449,
	60: __ccgo_ts + 469,
	61: __ccgo_ts + 490,
	62: __ccgo_ts + 514,
}

var ts_symbol_map = [63]TSSymbol{
	1:  uint16(sym_identifier),
	2:  uint16(anon_sym_import),
	3:  uint16(anon_sym_LPAREN),
	4:  uint16(anon_sym_RPAREN),
	5:  uint16(anon_sym_if),
	6:  uint16(anon_sym_else),
	7:  uint16(anon_sym_foreach),
	8:  uint16(anon_sym_COMMA),
	9:  uint16(anon_sym_LBRACE),
	10: uint16(anon_sym_RBRACE),
	11: uint16(anon_sym_EQ),
	12: uint16(anon_sym_PLUS_EQ),
	13: uint16(anon_sym_DASH_EQ),
	14: uint16(anon_sym_BANG),
	15: uint16(anon_sym_PLUS),
	16: uint16(anon_sym_DASH),
	17: uint16(anon_sym_LT),
	18: uint16(anon_sym_LT_EQ),
	19: uint16(anon_sym_GT),
	20: uint16(anon_sym_GT_EQ),
	21: uint16(anon_sym_EQ_EQ),
	22: uint16(anon_sym_BANG_EQ),
	23: uint16(anon_sym_AMP_AMP),
	24: uint16(anon_sym_PIPE_PIPE),
	25: uint16(anon_sym_LBRACK),
	26: uint16(anon_sym_RBRACK),
	27: uint16(anon_sym_DOT),
	28: uint16(anon_sym_DQUOTE),
	29: uint16(sym_escape_sequence),
	30: uint16(anon_sym_DOLLAR),
	31: uint16(anon_sym_DOLLAR_LBRACE),
	32: uint16(sym_integer),
	33: uint16(sym_hex),
	34: uint16(anon_sym_true),
	35: uint16(anon_sym_false),
	36: uint16(sym_comment),
	37: uint16(sym__string_content),
	38: uint16(sym_source_file),
	39: uint16(sym_statement),
	40: uint16(sym_import_statement),
	41: uint16(sym_if_statement),
	42: uint16(sym_else_statement),
	43: uint16(sym_foreach_statement),
	44: uint16(sym_block),
	45: uint16(sym_assignment_statement),
	46: uint16(sym_expression),
	47: uint16(sym_primary_expression),
	48: uint16(sym_unary_expression),
	49: uint16(sym_binary_expression),
	50: uint16(sym_call_expression),
	51: uint16(sym_array_access),
	52: uint16(sym_scope_access),
	53: uint16(sym_parenthesized_expression),
	54: uint16(sym_list),
	55: uint16(sym_string),
	56: uint16(sym_string_content),
	57: uint16(sym_expansion),
	58: uint16(sym_boolean),
	59: uint16(aux_sym_source_file_repeat1),
	60: uint16(aux_sym_if_statement_repeat1),
	61: uint16(aux_sym_call_expression_repeat1),
	62: uint16(aux_sym_string_content_repeat1),
}

var ts_symbol_metadata = [63]TSSymbolMetadata{
	0: {
		Fnamed: libc.BoolUint8(true1 != 0),
	},
	1: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	2: {
		Fvisible: libc.BoolUint8(true1 != 0),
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
	11: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	12: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	13: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	14: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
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
	},
	35: {
		Fvisible: libc.BoolUint8(true1 != 0),
	},
	36: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	37: {
		Fnamed: libc.BoolUint8(true1 != 0),
	},
	38: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	39: {
		Fnamed:     libc.BoolUint8(true1 != 0),
		Fsupertype: libc.BoolUint8(true1 != 0),
	},
	40: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	41: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	42: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	43: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	44: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	45: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	46: {
		Fnamed:     libc.BoolUint8(true1 != 0),
		Fsupertype: libc.BoolUint8(true1 != 0),
	},
	47: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	48: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	49: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	50: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	51: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
	},
	52: {
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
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
		Fvisible: libc.BoolUint8(true1 != 0),
		Fnamed:   libc.BoolUint8(true1 != 0),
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
	59: {},
	60: {},
	61: {},
	62: {},
}

type ts_field_identifiers = int32

const field_alternative = 1
const field_array = 2
const field_condition = 3
const field_consequence = 4
const field_field = 5
const field_function = 6
const field_index = 7
const field_item = 8
const field_left = 9
const field_list = 10
const field_operator = 11
const field_right = 12
const field_scope = 13

var ts_field_names = [14]uintptr{
	0:  libc.UintptrFromInt32(0),
	1:  __ccgo_ts + 537,
	2:  __ccgo_ts + 549,
	3:  __ccgo_ts + 555,
	4:  __ccgo_ts + 565,
	5:  __ccgo_ts + 577,
	6:  __ccgo_ts + 583,
	7:  __ccgo_ts + 592,
	8:  __ccgo_ts + 598,
	9:  __ccgo_ts + 603,
	10: __ccgo_ts + 404,
	11: __ccgo_ts + 608,
	12: __ccgo_ts + 617,
	13: __ccgo_ts + 623,
}

var ts_field_map_slices = [8]TSFieldMapSlice{
	1: {
		Flength: uint16(1),
	},
	2: {
		Findex:  uint16(1),
		Flength: uint16(3),
	},
	3: {
		Findex:  uint16(4),
		Flength: uint16(2),
	},
	4: {
		Findex:  uint16(6),
		Flength: uint16(2),
	},
	5: {
		Findex:  uint16(8),
		Flength: uint16(2),
	},
	6: {
		Findex:  uint16(10),
		Flength: uint16(1),
	},
	7: {
		Findex:  uint16(11),
		Flength: uint16(2),
	},
}

var ts_field_map_entries = [13]TSFieldMapEntry{
	0: {
		Ffield_id: uint16(field_function),
	},
	1: {
		Ffield_id: uint16(field_left),
	},
	2: {
		Ffield_id:    uint16(field_operator),
		Fchild_index: uint8(1),
	},
	3: {
		Ffield_id:    uint16(field_right),
		Fchild_index: uint8(2),
	},
	4: {
		Ffield_id:    uint16(field_field),
		Fchild_index: uint8(2),
	},
	5: {
		Ffield_id: uint16(field_scope),
	},
	6: {
		Ffield_id: uint16(field_array),
	},
	7: {
		Ffield_id:    uint16(field_index),
		Fchild_index: uint8(2),
	},
	8: {
		Ffield_id:    uint16(field_condition),
		Fchild_index: uint8(2),
	},
	9: {
		Ffield_id:    uint16(field_consequence),
		Fchild_index: uint8(4),
	},
	10: {
		Ffield_id:    uint16(field_alternative),
		Fchild_index: uint8(1),
	},
	11: {
		Ffield_id:    uint16(field_item),
		Fchild_index: uint8(2),
	},
	12: {
		Ffield_id:    uint16(field_list),
		Fchild_index: uint8(4),
	},
}

var ts_alias_sequences = [8][7]TSSymbol{}

var ts_non_terminal_alias_map = [1]uint16_t{}

var ts_primary_state_ids = [228]TSStateId{
	1:   uint16(1),
	2:   uint16(2),
	3:   uint16(3),
	4:   uint16(4),
	5:   uint16(5),
	6:   uint16(3),
	7:   uint16(4),
	8:   uint16(5),
	9:   uint16(5),
	10:  uint16(3),
	11:  uint16(11),
	12:  uint16(12),
	13:  uint16(13),
	14:  uint16(13),
	15:  uint16(15),
	16:  uint16(11),
	17:  uint16(12),
	18:  uint16(15),
	19:  uint16(19),
	20:  uint16(19),
	21:  uint16(21),
	22:  uint16(22),
	23:  uint16(23),
	24:  uint16(21),
	25:  uint16(23),
	26:  uint16(22),
	27:  uint16(27),
	28:  uint16(28),
	29:  uint16(28),
	30:  uint16(27),
	31:  uint16(31),
	32:  uint16(32),
	33:  uint16(33),
	34:  uint16(34),
	35:  uint16(35),
	36:  uint16(36),
	37:  uint16(35),
	38:  uint16(36),
	39:  uint16(34),
	40:  uint16(31),
	41:  uint16(41),
	42:  uint16(42),
	43:  uint16(43),
	44:  uint16(44),
	45:  uint16(45),
	46:  uint16(46),
	47:  uint16(47),
	48:  uint16(48),
	49:  uint16(49),
	50:  uint16(50),
	51:  uint16(51),
	52:  uint16(33),
	53:  uint16(43),
	54:  uint16(54),
	55:  uint16(48),
	56:  uint16(56),
	57:  uint16(57),
	58:  uint16(42),
	59:  uint16(59),
	60:  uint16(45),
	61:  uint16(44),
	62:  uint16(46),
	63:  uint16(47),
	64:  uint16(49),
	65:  uint16(51),
	66:  uint16(66),
	67:  uint16(50),
	68:  uint16(32),
	69:  uint16(54),
	70:  uint16(56),
	71:  uint16(66),
	72:  uint16(41),
	73:  uint16(59),
	74:  uint16(57),
	75:  uint16(75),
	76:  uint16(76),
	77:  uint16(77),
	78:  uint16(78),
	79:  uint16(79),
	80:  uint16(79),
	81:  uint16(77),
	82:  uint16(75),
	83:  uint16(83),
	84:  uint16(83),
	85:  uint16(78),
	86:  uint16(77),
	87:  uint16(79),
	88:  uint16(75),
	89:  uint16(76),
	90:  uint16(76),
	91:  uint16(83),
	92:  uint16(78),
	93:  uint16(93),
	94:  uint16(94),
	95:  uint16(95),
	96:  uint16(96),
	97:  uint16(97),
	98:  uint16(98),
	99:  uint16(95),
	100: uint16(95),
	101: uint16(101),
	102: uint16(97),
	103: uint16(98),
	104: uint16(104),
	105: uint16(101),
	106: uint16(106),
	107: uint16(107),
	108: uint16(94),
	109: uint16(93),
	110: uint16(104),
	111: uint16(98),
	112: uint16(97),
	113: uint16(104),
	114: uint16(101),
	115: uint16(93),
	116: uint16(94),
	117: uint16(96),
	118: uint16(118),
	119: uint16(119),
	120: uint16(120),
	121: uint16(119),
	122: uint16(106),
	123: uint16(107),
	124: uint16(23),
	125: uint16(19),
	126: uint16(22),
	127: uint16(28),
	128: uint16(128),
	129: uint16(129),
	130: uint16(130),
	131: uint16(130),
	132: uint16(13),
	133: uint16(11),
	134: uint16(128),
	135: uint16(31),
	136: uint16(129),
	137: uint16(137),
	138: uint16(49),
	139: uint16(56),
	140: uint16(48),
	141: uint16(141),
	142: uint16(54),
	143: uint16(57),
	144: uint16(45),
	145: uint16(33),
	146: uint16(21),
	147: uint16(66),
	148: uint16(32),
	149: uint16(46),
	150: uint16(47),
	151: uint16(59),
	152: uint16(152),
	153: uint16(141),
	154: uint16(51),
	155: uint16(137),
	156: uint16(34),
	157: uint16(35),
	158: uint16(36),
	159: uint16(27),
	160: uint16(41),
	161: uint16(141),
	162: uint16(42),
	163: uint16(43),
	164: uint16(137),
	165: uint16(165),
	166: uint16(166),
	167: uint16(165),
	168: uint16(168),
	169: uint16(169),
	170: uint16(170),
	171: uint16(171),
	172: uint16(172),
	173: uint16(169),
	174: uint16(174),
	175: uint16(175),
	176: uint16(169),
	177: uint16(175),
	178: uint16(174),
	179: uint16(172),
	180: uint16(180),
	181: uint16(170),
	182: uint16(182),
	183: uint16(180),
	184: uint16(182),
	185: uint16(171),
	186: uint16(175),
	187: uint16(187),
	188: uint16(187),
	189: uint16(187),
	190: uint16(190),
	191: uint16(190),
	192: uint16(190),
	193: uint16(193),
	194: uint16(194),
	195: uint16(195),
	196: uint16(196),
	197: uint16(197),
	198: uint16(197),
	199: uint16(199),
	200: uint16(200),
	201: uint16(201),
	202: uint16(201),
	203: uint16(200),
	204: uint16(201),
	205: uint16(200),
	206: uint16(206),
	207: uint16(207),
	208: uint16(206),
	209: uint16(209),
	210: uint16(207),
	211: uint16(211),
	212: uint16(212),
	213: uint16(213),
	214: uint16(214),
	215: uint16(215),
	216: uint16(215),
	217: uint16(213),
	218: uint16(218),
	219: uint16(215),
	220: uint16(213),
	221: uint16(211),
	222: uint16(222),
	223: uint16(223),
	224: uint16(223),
	225: uint16(214),
	226: uint16(212),
	227: uint16(222),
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
			state = uint16(9)
			goto next_state
		}
		if lookahead == int32('!') {
			state = uint16(18)
			goto next_state
		}
		if lookahead == int32('"') {
			state = uint16(34)
			goto next_state
		}
		if lookahead == int32('#') {
			state = uint16(41)
			goto next_state
		}
		if lookahead == int32('$') {
			state = uint16(36)
			goto next_state
		}
		if lookahead == int32('&') {
			state = uint16(2)
			goto next_state
		}
		if lookahead == int32('(') {
			state = uint16(10)
			goto next_state
		}
		if lookahead == int32(')') {
			state = uint16(11)
			goto next_state
		}
		if lookahead == int32('+') {
			state = uint16(20)
			goto next_state
		}
		if lookahead == int32(',') {
			state = uint16(12)
			goto next_state
		}
		if lookahead == int32('-') {
			state = uint16(22)
			goto next_state
		}
		if lookahead == int32('.') {
			state = uint16(33)
			goto next_state
		}
		if lookahead == int32('<') {
			state = uint16(23)
			goto next_state
		}
		if lookahead == int32('=') {
			state = uint16(15)
			goto next_state
		}
		if lookahead == int32('>') {
			state = uint16(25)
			goto next_state
		}
		if lookahead == int32('[') {
			state = uint16(31)
			goto next_state
		}
		if lookahead == int32('\\') {
			state = uint16(7)
			goto next_state
		}
		if lookahead == int32(']') {
			state = uint16(32)
			goto next_state
		}
		if lookahead == int32('{') {
			state = uint16(13)
			goto next_state
		}
		if lookahead == int32('|') {
			state = uint16(6)
			goto next_state
		}
		if lookahead == int32('}') {
			state = uint16(14)
			goto next_state
		}
		if int32('\t') <= lookahead && lookahead <= int32('\r') || lookahead == int32(' ') {
			skip = libc.BoolUint8(true1 != 0)
			state = uint16(0)
			goto next_state
		}
		if int32('0') <= lookahead && lookahead <= int32('9') {
			state = uint16(38)
			goto next_state
		}
		if int32('A') <= lookahead && lookahead <= int32('Z') || lookahead == int32('_') || int32('a') <= lookahead && lookahead <= int32('z') {
			state = uint16(40)
			goto next_state
		}
		return result
	case int32(1):
		if lookahead == int32('!') {
			state = uint16(3)
			goto next_state
		}
		if lookahead == int32('#') {
			state = uint16(41)
			goto next_state
		}
		if lookahead == int32('&') {
			state = uint16(2)
			goto next_state
		}
		if lookahead == int32('(') {
			state = uint16(10)
			goto next_state
		}
		if lookahead == int32(')') {
			state = uint16(11)
			goto next_state
		}
		if lookahead == int32('+') {
			state = uint16(19)
			goto next_state
		}
		if lookahead == int32(',') {
			state = uint16(12)
			goto next_state
		}
		if lookahead == int32('-') {
			state = uint16(21)
			goto next_state
		}
		if lookahead == int32('.') {
			state = uint16(33)
			goto next_state
		}
		if lookahead == int32('0') {
			state = uint16(5)
			goto next_state
		}
		if lookahead == int32('<') {
			state = uint16(23)
			goto next_state
		}
		if lookahead == int32('=') {
			state = uint16(4)
			goto next_state
		}
		if lookahead == int32('>') {
			state = uint16(25)
			goto next_state
		}
		if lookahead == int32('[') {
			state = uint16(31)
			goto next_state
		}
		if lookahead == int32(']') {
			state = uint16(32)
			goto next_state
		}
		if lookahead == int32('{') {
			state = uint16(13)
			goto next_state
		}
		if lookahead == int32('|') {
			state = uint16(6)
			goto next_state
		}
		if lookahead == int32('}') {
			state = uint16(14)
			goto next_state
		}
		if int32('\t') <= lookahead && lookahead <= int32('\r') || lookahead == int32(' ') {
			skip = libc.BoolUint8(true1 != 0)
			state = uint16(1)
			goto next_state
		}
		if int32('A') <= lookahead && lookahead <= int32('Z') || lookahead == int32('_') || int32('a') <= lookahead && lookahead <= int32('z') {
			state = uint16(40)
			goto next_state
		}
		return result
	case int32(2):
		if lookahead == int32('&') {
			state = uint16(29)
			goto next_state
		}
		return result
	case int32(3):
		if lookahead == int32('=') {
			state = uint16(28)
			goto next_state
		}
		return result
	case int32(4):
		if lookahead == int32('=') {
			state = uint16(27)
			goto next_state
		}
		return result
	case int32(5):
		if lookahead == int32('x') {
			state = uint16(8)
			goto next_state
		}
		return result
	case int32(6):
		if lookahead == int32('|') {
			state = uint16(30)
			goto next_state
		}
		return result
	case int32(7):
		if lookahead == int32('"') || lookahead == int32('$') || lookahead == int32('\\') {
			state = uint16(35)
			goto next_state
		}
		return result
	case int32(8):
		if int32('0') <= lookahead && lookahead <= int32('9') || int32('A') <= lookahead && lookahead <= int32('F') || int32('a') <= lookahead && lookahead <= int32('f') {
			state = uint16(39)
			goto next_state
		}
		return result
	case int32(9):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(ts_builtin_sym_end)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(10):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LPAREN)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(11):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_RPAREN)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(12):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_COMMA)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(13):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LBRACE)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(14):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_RBRACE)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(15):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_EQ)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('=') {
			state = uint16(27)
			goto next_state
		}
		return result
	case int32(16):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_PLUS_EQ)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(17):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_DASH_EQ)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(18):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_BANG)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('=') {
			state = uint16(28)
			goto next_state
		}
		return result
	case int32(19):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_PLUS)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(20):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_PLUS)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('=') {
			state = uint16(16)
			goto next_state
		}
		return result
	case int32(21):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_DASH)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(22):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_DASH)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('=') {
			state = uint16(17)
			goto next_state
		}
		if int32('0') <= lookahead && lookahead <= int32('9') {
			state = uint16(38)
			goto next_state
		}
		return result
	case int32(23):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LT)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('=') {
			state = uint16(24)
			goto next_state
		}
		return result
	case int32(24):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LT_EQ)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(25):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_GT)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('=') {
			state = uint16(26)
			goto next_state
		}
		return result
	case int32(26):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_GT_EQ)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(27):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_EQ_EQ)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(28):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_BANG_EQ)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(29):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_AMP_AMP)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(30):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_PIPE_PIPE)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(31):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_LBRACK)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(32):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_RBRACK)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(33):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_DOT)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(34):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_DQUOTE)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(35):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_escape_sequence)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(36):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_DOLLAR)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead == int32('{') {
			state = uint16(37)
			goto next_state
		}
		return result
	case int32(37):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_DOLLAR_LBRACE)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(38):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_integer)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if int32('0') <= lookahead && lookahead <= int32('9') {
			state = uint16(38)
			goto next_state
		}
		return result
	case int32(39):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_hex)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if int32('0') <= lookahead && lookahead <= int32('9') || int32('A') <= lookahead && lookahead <= int32('F') || int32('a') <= lookahead && lookahead <= int32('f') {
			state = uint16(39)
			goto next_state
		}
		return result
	case int32(40):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_identifier)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if int32('0') <= lookahead && lookahead <= int32('9') || int32('A') <= lookahead && lookahead <= int32('Z') || lookahead == int32('_') || int32('a') <= lookahead && lookahead <= int32('z') {
			state = uint16(40)
			goto next_state
		}
		return result
	case int32(41):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(sym_comment)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		if lookahead != 0 && lookahead != int32('\n') {
			state = uint16(41)
			goto next_state
		}
		return result
	default:
		return libc.BoolUint8(false1 != 0)
	}
	return r
}

func ts_lex_keywords(tls *libc.TLS, lexer uintptr, state TSStateId) (r uint8) {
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
		if lookahead == int32('e') {
			state = uint16(1)
			goto next_state
		}
		if lookahead == int32('f') {
			state = uint16(2)
			goto next_state
		}
		if lookahead == int32('i') {
			state = uint16(3)
			goto next_state
		}
		if lookahead == int32('t') {
			state = uint16(4)
			goto next_state
		}
		if int32('\t') <= lookahead && lookahead <= int32('\r') || lookahead == int32(' ') {
			skip = libc.BoolUint8(true1 != 0)
			state = uint16(0)
			goto next_state
		}
		return result
	case int32(1):
		if lookahead == int32('l') {
			state = uint16(5)
			goto next_state
		}
		return result
	case int32(2):
		if lookahead == int32('a') {
			state = uint16(6)
			goto next_state
		}
		if lookahead == int32('o') {
			state = uint16(7)
			goto next_state
		}
		return result
	case int32(3):
		if lookahead == int32('f') {
			state = uint16(8)
			goto next_state
		}
		if lookahead == int32('m') {
			state = uint16(9)
			goto next_state
		}
		return result
	case int32(4):
		if lookahead == int32('r') {
			state = uint16(10)
			goto next_state
		}
		return result
	case int32(5):
		if lookahead == int32('s') {
			state = uint16(11)
			goto next_state
		}
		return result
	case int32(6):
		if lookahead == int32('l') {
			state = uint16(12)
			goto next_state
		}
		return result
	case int32(7):
		if lookahead == int32('r') {
			state = uint16(13)
			goto next_state
		}
		return result
	case int32(8):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_if)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(9):
		if lookahead == int32('p') {
			state = uint16(14)
			goto next_state
		}
		return result
	case int32(10):
		if lookahead == int32('u') {
			state = uint16(15)
			goto next_state
		}
		return result
	case int32(11):
		if lookahead == int32('e') {
			state = uint16(16)
			goto next_state
		}
		return result
	case int32(12):
		if lookahead == int32('s') {
			state = uint16(17)
			goto next_state
		}
		return result
	case int32(13):
		if lookahead == int32('e') {
			state = uint16(18)
			goto next_state
		}
		return result
	case int32(14):
		if lookahead == int32('o') {
			state = uint16(19)
			goto next_state
		}
		return result
	case int32(15):
		if lookahead == int32('e') {
			state = uint16(20)
			goto next_state
		}
		return result
	case int32(16):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_else)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(17):
		if lookahead == int32('e') {
			state = uint16(21)
			goto next_state
		}
		return result
	case int32(18):
		if lookahead == int32('a') {
			state = uint16(22)
			goto next_state
		}
		return result
	case int32(19):
		if lookahead == int32('r') {
			state = uint16(23)
			goto next_state
		}
		return result
	case int32(20):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_true)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(21):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_false)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(22):
		if lookahead == int32('c') {
			state = uint16(24)
			goto next_state
		}
		return result
	case int32(23):
		if lookahead == int32('t') {
			state = uint16(25)
			goto next_state
		}
		return result
	case int32(24):
		if lookahead == int32('h') {
			state = uint16(26)
			goto next_state
		}
		return result
	case int32(25):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_import)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	case int32(26):
		result = libc.BoolUint8(true1 != 0)
		(*TSLexer)(unsafe.Pointer(lexer)).Fresult_symbol = uint16(anon_sym_foreach)
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TSLexer)(unsafe.Pointer(lexer)).Fmark_end})))(tls, lexer)
		return result
	default:
		return libc.BoolUint8(false1 != 0)
	}
	return r
}

var ts_lex_modes = [228]TSLexMode{
	0: {
		Fexternal_lex_state: uint16(1),
	},
	1:   {},
	2:   {},
	3:   {},
	4:   {},
	5:   {},
	6:   {},
	7:   {},
	8:   {},
	9:   {},
	10:  {},
	11:  {},
	12:  {},
	13:  {},
	14:  {},
	15:  {},
	16:  {},
	17:  {},
	18:  {},
	19:  {},
	20:  {},
	21:  {},
	22:  {},
	23:  {},
	24:  {},
	25:  {},
	26:  {},
	27:  {},
	28:  {},
	29:  {},
	30:  {},
	31:  {},
	32:  {},
	33:  {},
	34:  {},
	35:  {},
	36:  {},
	37:  {},
	38:  {},
	39:  {},
	40:  {},
	41:  {},
	42:  {},
	43:  {},
	44:  {},
	45:  {},
	46:  {},
	47:  {},
	48:  {},
	49:  {},
	50:  {},
	51:  {},
	52:  {},
	53:  {},
	54:  {},
	55:  {},
	56:  {},
	57:  {},
	58:  {},
	59:  {},
	60:  {},
	61:  {},
	62:  {},
	63:  {},
	64:  {},
	65:  {},
	66:  {},
	67:  {},
	68:  {},
	69:  {},
	70:  {},
	71:  {},
	72:  {},
	73:  {},
	74:  {},
	75:  {},
	76:  {},
	77:  {},
	78:  {},
	79:  {},
	80:  {},
	81:  {},
	82:  {},
	83:  {},
	84:  {},
	85:  {},
	86:  {},
	87:  {},
	88:  {},
	89:  {},
	90:  {},
	91:  {},
	92:  {},
	93:  {},
	94:  {},
	95:  {},
	96:  {},
	97:  {},
	98:  {},
	99:  {},
	100: {},
	101: {},
	102: {},
	103: {},
	104: {},
	105: {},
	106: {},
	107: {},
	108: {},
	109: {},
	110: {},
	111: {},
	112: {},
	113: {},
	114: {},
	115: {},
	116: {},
	117: {},
	118: {},
	119: {},
	120: {},
	121: {},
	122: {},
	123: {},
	124: {
		Flex_state: uint16(1),
	},
	125: {
		Flex_state: uint16(1),
	},
	126: {
		Flex_state: uint16(1),
	},
	127: {
		Flex_state: uint16(1),
	},
	128: {},
	129: {},
	130: {},
	131: {},
	132: {
		Flex_state: uint16(1),
	},
	133: {
		Flex_state: uint16(1),
	},
	134: {},
	135: {
		Flex_state: uint16(1),
	},
	136: {},
	137: {
		Flex_state: uint16(1),
	},
	138: {
		Flex_state: uint16(1),
	},
	139: {
		Flex_state: uint16(1),
	},
	140: {
		Flex_state: uint16(1),
	},
	141: {
		Flex_state: uint16(1),
	},
	142: {
		Flex_state: uint16(1),
	},
	143: {
		Flex_state: uint16(1),
	},
	144: {
		Flex_state: uint16(1),
	},
	145: {
		Flex_state: uint16(1),
	},
	146: {
		Flex_state: uint16(1),
	},
	147: {
		Flex_state: uint16(1),
	},
	148: {
		Flex_state: uint16(1),
	},
	149: {
		Flex_state: uint16(1),
	},
	150: {
		Flex_state: uint16(1),
	},
	151: {
		Flex_state: uint16(1),
	},
	152: {
		Flex_state: uint16(1),
	},
	153: {
		Flex_state: uint16(1),
	},
	154: {
		Flex_state: uint16(1),
	},
	155: {
		Flex_state: uint16(1),
	},
	156: {
		Flex_state: uint16(1),
	},
	157: {
		Flex_state: uint16(1),
	},
	158: {
		Flex_state: uint16(1),
	},
	159: {
		Flex_state: uint16(1),
	},
	160: {
		Flex_state: uint16(1),
	},
	161: {
		Flex_state: uint16(1),
	},
	162: {
		Flex_state: uint16(1),
	},
	163: {
		Flex_state: uint16(1),
	},
	164: {
		Flex_state: uint16(1),
	},
	165: {},
	166: {
		Flex_state: uint16(1),
	},
	167: {},
	168: {
		Flex_state: uint16(1),
	},
	169: {
		Flex_state: uint16(1),
	},
	170: {
		Flex_state: uint16(1),
	},
	171: {
		Flex_state: uint16(1),
	},
	172: {},
	173: {
		Flex_state: uint16(1),
	},
	174: {},
	175: {
		Flex_state: uint16(1),
	},
	176: {
		Flex_state: uint16(1),
	},
	177: {
		Flex_state: uint16(1),
	},
	178: {},
	179: {},
	180: {},
	181: {
		Flex_state: uint16(1),
	},
	182: {
		Flex_state: uint16(1),
	},
	183: {},
	184: {
		Flex_state: uint16(1),
	},
	185: {
		Flex_state: uint16(1),
	},
	186: {
		Flex_state: uint16(1),
	},
	187: {
		Flex_state: uint16(1),
	},
	188: {
		Flex_state: uint16(1),
	},
	189: {
		Flex_state: uint16(1),
	},
	190: {
		Fexternal_lex_state: uint16(1),
	},
	191: {
		Fexternal_lex_state: uint16(1),
	},
	192: {
		Fexternal_lex_state: uint16(1),
	},
	193: {
		Fexternal_lex_state: uint16(1),
	},
	194: {
		Fexternal_lex_state: uint16(1),
	},
	195: {
		Fexternal_lex_state: uint16(1),
	},
	196: {
		Fexternal_lex_state: uint16(1),
	},
	197: {},
	198: {},
	199: {},
	200: {},
	201: {},
	202: {},
	203: {},
	204: {},
	205: {},
	206: {},
	207: {},
	208: {},
	209: {
		Flex_state: uint16(1),
	},
	210: {},
	211: {},
	212: {},
	213: {},
	214: {},
	215: {},
	216: {},
	217: {},
	218: {},
	219: {},
	220: {},
	221: {},
	222: {},
	223: {},
	224: {},
	225: {},
	226: {},
	227: {},
}

var ts_parse_table = [11][63]uint16_t{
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
		11: uint16(1),
		12: uint16(1),
		13: uint16(1),
		14: uint16(1),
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
		29: uint16(1),
		30: uint16(1),
		31: uint16(1),
		32: uint16(1),
		34: uint16(1),
		35: uint16(1),
		36: uint16(3),
		37: uint16(1),
	},
	1: {
		0:  uint16(5),
		1:  uint16(7),
		2:  uint16(9),
		3:  uint16(11),
		5:  uint16(13),
		7:  uint16(15),
		9:  uint16(17),
		14: uint16(19),
		25: uint16(21),
		28: uint16(23),
		32: uint16(25),
		34: uint16(27),
		35: uint16(27),
		36: uint16(3),
		38: uint16(218),
		39: uint16(2),
		40: uint16(172),
		41: uint16(172),
		43: uint16(172),
		44: uint16(53),
		45: uint16(172),
		46: uint16(67),
		47: uint16(72),
		48: uint16(72),
		49: uint16(72),
		50: uint16(53),
		51: uint16(15),
		52: uint16(15),
		53: uint16(53),
		54: uint16(53),
		55: uint16(53),
		58: uint16(53),
		59: uint16(2),
	},
	2: {
		0:  uint16(29),
		1:  uint16(7),
		2:  uint16(9),
		3:  uint16(11),
		5:  uint16(13),
		7:  uint16(15),
		9:  uint16(17),
		14: uint16(19),
		25: uint16(21),
		28: uint16(23),
		32: uint16(25),
		34: uint16(27),
		35: uint16(27),
		36: uint16(3),
		39: uint16(7),
		40: uint16(172),
		41: uint16(172),
		43: uint16(172),
		44: uint16(53),
		45: uint16(172),
		46: uint16(67),
		47: uint16(72),
		48: uint16(72),
		49: uint16(72),
		50: uint16(53),
		51: uint16(15),
		52: uint16(15),
		53: uint16(53),
		54: uint16(53),
		55: uint16(53),
		58: uint16(53),
		59: uint16(7),
	},
	3: {
		1:  uint16(31),
		2:  uint16(33),
		3:  uint16(35),
		5:  uint16(37),
		7:  uint16(39),
		9:  uint16(41),
		10: uint16(43),
		14: uint16(45),
		25: uint16(47),
		28: uint16(49),
		32: uint16(51),
		34: uint16(53),
		35: uint16(53),
		36: uint16(3),
		39: uint16(9),
		40: uint16(179),
		41: uint16(179),
		43: uint16(179),
		44: uint16(43),
		45: uint16(179),
		46: uint16(50),
		47: uint16(41),
		48: uint16(41),
		49: uint16(41),
		50: uint16(43),
		51: uint16(18),
		52: uint16(18),
		53: uint16(43),
		54: uint16(43),
		55: uint16(43),
		58: uint16(43),
		59: uint16(9),
	},
	4: {
		1:  uint16(55),
		2:  uint16(58),
		3:  uint16(61),
		5:  uint16(64),
		7:  uint16(67),
		9:  uint16(70),
		10: uint16(73),
		14: uint16(75),
		25: uint16(78),
		28: uint16(81),
		32: uint16(84),
		34: uint16(87),
		35: uint16(87),
		36: uint16(3),
		39: uint16(4),
		40: uint16(179),
		41: uint16(179),
		43: uint16(179),
		44: uint16(43),
		45: uint16(179),
		46: uint16(50),
		47: uint16(41),
		48: uint16(41),
		49: uint16(41),
		50: uint16(43),
		51: uint16(18),
		52: uint16(18),
		53: uint16(43),
		54: uint16(43),
		55: uint16(43),
		58: uint16(43),
		59: uint16(4),
	},
	5: {
		1:  uint16(31),
		2:  uint16(33),
		3:  uint16(35),
		5:  uint16(37),
		7:  uint16(39),
		9:  uint16(41),
		10: uint16(90),
		14: uint16(45),
		25: uint16(47),
		28: uint16(49),
		32: uint16(51),
		34: uint16(53),
		35: uint16(53),
		36: uint16(3),
		39: uint16(4),
		40: uint16(179),
		41: uint16(179),
		43: uint16(179),
		44: uint16(43),
		45: uint16(179),
		46: uint16(50),
		47: uint16(41),
		48: uint16(41),
		49: uint16(41),
		50: uint16(43),
		51: uint16(18),
		52: uint16(18),
		53: uint16(43),
		54: uint16(43),
		55: uint16(43),
		58: uint16(43),
		59: uint16(4),
	},
	6: {
		1:  uint16(31),
		2:  uint16(33),
		3:  uint16(35),
		5:  uint16(37),
		7:  uint16(39),
		9:  uint16(41),
		10: uint16(92),
		14: uint16(45),
		25: uint16(47),
		28: uint16(49),
		32: uint16(51),
		34: uint16(53),
		35: uint16(53),
		36: uint16(3),
		39: uint16(8),
		40: uint16(179),
		41: uint16(179),
		43: uint16(179),
		44: uint16(43),
		45: uint16(179),
		46: uint16(50),
		47: uint16(41),
		48: uint16(41),
		49: uint16(41),
		50: uint16(43),
		51: uint16(18),
		52: uint16(18),
		53: uint16(43),
		54: uint16(43),
		55: uint16(43),
		58: uint16(43),
		59: uint16(8),
	},
	7: {
		0:  uint16(73),
		1:  uint16(94),
		2:  uint16(97),
		3:  uint16(100),
		5:  uint16(103),
		7:  uint16(106),
		9:  uint16(109),
		14: uint16(112),
		25: uint16(115),
		28: uint16(118),
		32: uint16(121),
		34: uint16(124),
		35: uint16(124),
		36: uint16(3),
		39: uint16(7),
		40: uint16(172),
		41: uint16(172),
		43: uint16(172),
		44: uint16(53),
		45: uint16(172),
		46: uint16(67),
		47: uint16(72),
		48: uint16(72),
		49: uint16(72),
		50: uint16(53),
		51: uint16(15),
		52: uint16(15),
		53: uint16(53),
		54: uint16(53),
		55: uint16(53),
		58: uint16(53),
		59: uint16(7),
	},
	8: {
		1:  uint16(31),
		2:  uint16(33),
		3:  uint16(35),
		5:  uint16(37),
		7:  uint16(39),
		9:  uint16(41),
		10: uint16(127),
		14: uint16(45),
		25: uint16(47),
		28: uint16(49),
		32: uint16(51),
		34: uint16(53),
		35: uint16(53),
		36: uint16(3),
		39: uint16(4),
		40: uint16(179),
		41: uint16(179),
		43: uint16(179),
		44: uint16(43),
		45: uint16(179),
		46: uint16(50),
		47: uint16(41),
		48: uint16(41),
		49: uint16(41),
		50: uint16(43),
		51: uint16(18),
		52: uint16(18),
		53: uint16(43),
		54: uint16(43),
		55: uint16(43),
		58: uint16(43),
		59: uint16(4),
	},
	9: {
		1:  uint16(31),
		2:  uint16(33),
		3:  uint16(35),
		5:  uint16(37),
		7:  uint16(39),
		9:  uint16(41),
		10: uint16(129),
		14: uint16(45),
		25: uint16(47),
		28: uint16(49),
		32: uint16(51),
		34: uint16(53),
		35: uint16(53),
		36: uint16(3),
		39: uint16(4),
		40: uint16(179),
		41: uint16(179),
		43: uint16(179),
		44: uint16(43),
		45: uint16(179),
		46: uint16(50),
		47: uint16(41),
		48: uint16(41),
		49: uint16(41),
		50: uint16(43),
		51: uint16(18),
		52: uint16(18),
		53: uint16(43),
		54: uint16(43),
		55: uint16(43),
		58: uint16(43),
		59: uint16(4),
	},
	10: {
		1:  uint16(31),
		2:  uint16(33),
		3:  uint16(35),
		5:  uint16(37),
		7:  uint16(39),
		9:  uint16(41),
		10: uint16(131),
		14: uint16(45),
		25: uint16(47),
		28: uint16(49),
		32: uint16(51),
		34: uint16(53),
		35: uint16(53),
		36: uint16(3),
		39: uint16(5),
		40: uint16(179),
		41: uint16(179),
		43: uint16(179),
		44: uint16(43),
		45: uint16(179),
		46: uint16(50),
		47: uint16(41),
		48: uint16(41),
		49: uint16(41),
		50: uint16(43),
		51: uint16(18),
		52: uint16(18),
		53: uint16(43),
		54: uint16(43),
		55: uint16(43),
		58: uint16(43),
		59: uint16(5),
	},
}

var ts_small_parse_table = [6883]uint16_t{
	0:    uint16(3),
	1:    uint16(3),
	2:    uint16(1),
	3:    uint16(sym_comment),
	4:    uint16(135),
	5:    uint16(12),
	6:    uint16(anon_sym_import),
	7:    uint16(anon_sym_if),
	8:    uint16(anon_sym_foreach),
	9:    uint16(anon_sym_EQ),
	10:   uint16(anon_sym_BANG),
	11:   uint16(anon_sym_PLUS),
	12:   uint16(anon_sym_DASH),
	13:   uint16(anon_sym_LT),
	14:   uint16(anon_sym_GT),
	15:   uint16(anon_sym_true),
	16:   uint16(anon_sym_false),
	17:   uint16(sym_identifier),
	18:   uint16(133),
	19:   uint16(15),
	21:   uint16(anon_sym_LPAREN),
	22:   uint16(anon_sym_LBRACE),
	23:   uint16(anon_sym_PLUS_EQ),
	24:   uint16(anon_sym_DASH_EQ),
	25:   uint16(anon_sym_LT_EQ),
	26:   uint16(anon_sym_GT_EQ),
	27:   uint16(anon_sym_EQ_EQ),
	28:   uint16(anon_sym_BANG_EQ),
	29:   uint16(anon_sym_AMP_AMP),
	30:   uint16(anon_sym_PIPE_PIPE),
	31:   uint16(anon_sym_LBRACK),
	32:   uint16(anon_sym_DOT),
	33:   uint16(anon_sym_DQUOTE),
	34:   uint16(sym_integer),
	35:   uint16(6),
	36:   uint16(3),
	37:   uint16(1),
	38:   uint16(sym_comment),
	39:   uint16(141),
	40:   uint16(1),
	41:   uint16(anon_sym_LPAREN),
	42:   uint16(143),
	43:   uint16(1),
	44:   uint16(anon_sym_EQ),
	45:   uint16(145),
	46:   uint16(2),
	47:   uint16(anon_sym_PLUS_EQ),
	48:   uint16(anon_sym_DASH_EQ),
	49:   uint16(139),
	50:   uint16(11),
	51:   uint16(anon_sym_import),
	52:   uint16(anon_sym_if),
	53:   uint16(anon_sym_foreach),
	54:   uint16(anon_sym_BANG),
	55:   uint16(anon_sym_PLUS),
	56:   uint16(anon_sym_DASH),
	57:   uint16(anon_sym_LT),
	58:   uint16(anon_sym_GT),
	59:   uint16(anon_sym_true),
	60:   uint16(anon_sym_false),
	61:   uint16(sym_identifier),
	62:   uint16(137),
	63:   uint16(12),
	65:   uint16(anon_sym_LBRACE),
	66:   uint16(anon_sym_LT_EQ),
	67:   uint16(anon_sym_GT_EQ),
	68:   uint16(anon_sym_EQ_EQ),
	69:   uint16(anon_sym_BANG_EQ),
	70:   uint16(anon_sym_AMP_AMP),
	71:   uint16(anon_sym_PIPE_PIPE),
	72:   uint16(anon_sym_LBRACK),
	73:   uint16(anon_sym_DOT),
	74:   uint16(anon_sym_DQUOTE),
	75:   uint16(sym_integer),
	76:   uint16(3),
	77:   uint16(3),
	78:   uint16(1),
	79:   uint16(sym_comment),
	80:   uint16(147),
	81:   uint16(12),
	82:   uint16(anon_sym_import),
	83:   uint16(anon_sym_if),
	84:   uint16(anon_sym_foreach),
	85:   uint16(anon_sym_EQ),
	86:   uint16(anon_sym_BANG),
	87:   uint16(anon_sym_PLUS),
	88:   uint16(anon_sym_DASH),
	89:   uint16(anon_sym_LT),
	90:   uint16(anon_sym_GT),
	91:   uint16(anon_sym_true),
	92:   uint16(anon_sym_false),
	93:   uint16(sym_identifier),
	94:   uint16(149),
	95:   uint16(15),
	96:   uint16(anon_sym_LPAREN),
	97:   uint16(anon_sym_LBRACE),
	98:   uint16(anon_sym_RBRACE),
	99:   uint16(anon_sym_PLUS_EQ),
	100:  uint16(anon_sym_DASH_EQ),
	101:  uint16(anon_sym_LT_EQ),
	102:  uint16(anon_sym_GT_EQ),
	103:  uint16(anon_sym_EQ_EQ),
	104:  uint16(anon_sym_BANG_EQ),
	105:  uint16(anon_sym_AMP_AMP),
	106:  uint16(anon_sym_PIPE_PIPE),
	107:  uint16(anon_sym_LBRACK),
	108:  uint16(anon_sym_DOT),
	109:  uint16(anon_sym_DQUOTE),
	110:  uint16(sym_integer),
	111:  uint16(3),
	112:  uint16(3),
	113:  uint16(1),
	114:  uint16(sym_comment),
	115:  uint16(147),
	116:  uint16(12),
	117:  uint16(anon_sym_import),
	118:  uint16(anon_sym_if),
	119:  uint16(anon_sym_foreach),
	120:  uint16(anon_sym_EQ),
	121:  uint16(anon_sym_BANG),
	122:  uint16(anon_sym_PLUS),
	123:  uint16(anon_sym_DASH),
	124:  uint16(anon_sym_LT),
	125:  uint16(anon_sym_GT),
	126:  uint16(anon_sym_true),
	127:  uint16(anon_sym_false),
	128:  uint16(sym_identifier),
	129:  uint16(149),
	130:  uint16(15),
	132:  uint16(anon_sym_LPAREN),
	133:  uint16(anon_sym_LBRACE),
	134:  uint16(anon_sym_PLUS_EQ),
	135:  uint16(anon_sym_DASH_EQ),
	136:  uint16(anon_sym_LT_EQ),
	137:  uint16(anon_sym_GT_EQ),
	138:  uint16(anon_sym_EQ_EQ),
	139:  uint16(anon_sym_BANG_EQ),
	140:  uint16(anon_sym_AMP_AMP),
	141:  uint16(anon_sym_PIPE_PIPE),
	142:  uint16(anon_sym_LBRACK),
	143:  uint16(anon_sym_DOT),
	144:  uint16(anon_sym_DQUOTE),
	145:  uint16(sym_integer),
	146:  uint16(5),
	147:  uint16(3),
	148:  uint16(1),
	149:  uint16(sym_comment),
	150:  uint16(143),
	151:  uint16(1),
	152:  uint16(anon_sym_EQ),
	153:  uint16(145),
	154:  uint16(2),
	155:  uint16(anon_sym_PLUS_EQ),
	156:  uint16(anon_sym_DASH_EQ),
	157:  uint16(139),
	158:  uint16(11),
	159:  uint16(anon_sym_import),
	160:  uint16(anon_sym_if),
	161:  uint16(anon_sym_foreach),
	162:  uint16(anon_sym_BANG),
	163:  uint16(anon_sym_PLUS),
	164:  uint16(anon_sym_DASH),
	165:  uint16(anon_sym_LT),
	166:  uint16(anon_sym_GT),
	167:  uint16(anon_sym_true),
	168:  uint16(anon_sym_false),
	169:  uint16(sym_identifier),
	170:  uint16(137),
	171:  uint16(13),
	173:  uint16(anon_sym_LPAREN),
	174:  uint16(anon_sym_LBRACE),
	175:  uint16(anon_sym_LT_EQ),
	176:  uint16(anon_sym_GT_EQ),
	177:  uint16(anon_sym_EQ_EQ),
	178:  uint16(anon_sym_BANG_EQ),
	179:  uint16(anon_sym_AMP_AMP),
	180:  uint16(anon_sym_PIPE_PIPE),
	181:  uint16(anon_sym_LBRACK),
	182:  uint16(anon_sym_DOT),
	183:  uint16(anon_sym_DQUOTE),
	184:  uint16(sym_integer),
	185:  uint16(3),
	186:  uint16(3),
	187:  uint16(1),
	188:  uint16(sym_comment),
	189:  uint16(135),
	190:  uint16(12),
	191:  uint16(anon_sym_import),
	192:  uint16(anon_sym_if),
	193:  uint16(anon_sym_foreach),
	194:  uint16(anon_sym_EQ),
	195:  uint16(anon_sym_BANG),
	196:  uint16(anon_sym_PLUS),
	197:  uint16(anon_sym_DASH),
	198:  uint16(anon_sym_LT),
	199:  uint16(anon_sym_GT),
	200:  uint16(anon_sym_true),
	201:  uint16(anon_sym_false),
	202:  uint16(sym_identifier),
	203:  uint16(133),
	204:  uint16(15),
	205:  uint16(anon_sym_LPAREN),
	206:  uint16(anon_sym_LBRACE),
	207:  uint16(anon_sym_RBRACE),
	208:  uint16(anon_sym_PLUS_EQ),
	209:  uint16(anon_sym_DASH_EQ),
	210:  uint16(anon_sym_LT_EQ),
	211:  uint16(anon_sym_GT_EQ),
	212:  uint16(anon_sym_EQ_EQ),
	213:  uint16(anon_sym_BANG_EQ),
	214:  uint16(anon_sym_AMP_AMP),
	215:  uint16(anon_sym_PIPE_PIPE),
	216:  uint16(anon_sym_LBRACK),
	217:  uint16(anon_sym_DOT),
	218:  uint16(anon_sym_DQUOTE),
	219:  uint16(sym_integer),
	220:  uint16(6),
	221:  uint16(3),
	222:  uint16(1),
	223:  uint16(sym_comment),
	224:  uint16(151),
	225:  uint16(1),
	226:  uint16(anon_sym_LPAREN),
	227:  uint16(153),
	228:  uint16(1),
	229:  uint16(anon_sym_EQ),
	230:  uint16(155),
	231:  uint16(2),
	232:  uint16(anon_sym_PLUS_EQ),
	233:  uint16(anon_sym_DASH_EQ),
	234:  uint16(139),
	235:  uint16(11),
	236:  uint16(anon_sym_import),
	237:  uint16(anon_sym_if),
	238:  uint16(anon_sym_foreach),
	239:  uint16(anon_sym_BANG),
	240:  uint16(anon_sym_PLUS),
	241:  uint16(anon_sym_DASH),
	242:  uint16(anon_sym_LT),
	243:  uint16(anon_sym_GT),
	244:  uint16(anon_sym_true),
	245:  uint16(anon_sym_false),
	246:  uint16(sym_identifier),
	247:  uint16(137),
	248:  uint16(12),
	249:  uint16(anon_sym_LBRACE),
	250:  uint16(anon_sym_RBRACE),
	251:  uint16(anon_sym_LT_EQ),
	252:  uint16(anon_sym_GT_EQ),
	253:  uint16(anon_sym_EQ_EQ),
	254:  uint16(anon_sym_BANG_EQ),
	255:  uint16(anon_sym_AMP_AMP),
	256:  uint16(anon_sym_PIPE_PIPE),
	257:  uint16(anon_sym_LBRACK),
	258:  uint16(anon_sym_DOT),
	259:  uint16(anon_sym_DQUOTE),
	260:  uint16(sym_integer),
	261:  uint16(5),
	262:  uint16(3),
	263:  uint16(1),
	264:  uint16(sym_comment),
	265:  uint16(153),
	266:  uint16(1),
	267:  uint16(anon_sym_EQ),
	268:  uint16(155),
	269:  uint16(2),
	270:  uint16(anon_sym_PLUS_EQ),
	271:  uint16(anon_sym_DASH_EQ),
	272:  uint16(139),
	273:  uint16(11),
	274:  uint16(anon_sym_import),
	275:  uint16(anon_sym_if),
	276:  uint16(anon_sym_foreach),
	277:  uint16(anon_sym_BANG),
	278:  uint16(anon_sym_PLUS),
	279:  uint16(anon_sym_DASH),
	280:  uint16(anon_sym_LT),
	281:  uint16(anon_sym_GT),
	282:  uint16(anon_sym_true),
	283:  uint16(anon_sym_false),
	284:  uint16(sym_identifier),
	285:  uint16(137),
	286:  uint16(13),
	287:  uint16(anon_sym_LPAREN),
	288:  uint16(anon_sym_LBRACE),
	289:  uint16(anon_sym_RBRACE),
	290:  uint16(anon_sym_LT_EQ),
	291:  uint16(anon_sym_GT_EQ),
	292:  uint16(anon_sym_EQ_EQ),
	293:  uint16(anon_sym_BANG_EQ),
	294:  uint16(anon_sym_AMP_AMP),
	295:  uint16(anon_sym_PIPE_PIPE),
	296:  uint16(anon_sym_LBRACK),
	297:  uint16(anon_sym_DOT),
	298:  uint16(anon_sym_DQUOTE),
	299:  uint16(sym_integer),
	300:  uint16(4),
	301:  uint16(3),
	302:  uint16(1),
	303:  uint16(sym_comment),
	304:  uint16(59),
	305:  uint16(1),
	306:  uint16(sym_block),
	307:  uint16(159),
	308:  uint16(10),
	309:  uint16(anon_sym_import),
	310:  uint16(anon_sym_if),
	311:  uint16(anon_sym_foreach),
	312:  uint16(anon_sym_BANG),
	313:  uint16(anon_sym_DASH),
	314:  uint16(anon_sym_LT),
	315:  uint16(anon_sym_GT),
	316:  uint16(anon_sym_true),
	317:  uint16(anon_sym_false),
	318:  uint16(sym_identifier),
	319:  uint16(157),
	320:  uint16(14),
	322:  uint16(anon_sym_LPAREN),
	323:  uint16(anon_sym_LBRACE),
	324:  uint16(anon_sym_PLUS),
	325:  uint16(anon_sym_LT_EQ),
	326:  uint16(anon_sym_GT_EQ),
	327:  uint16(anon_sym_EQ_EQ),
	328:  uint16(anon_sym_BANG_EQ),
	329:  uint16(anon_sym_AMP_AMP),
	330:  uint16(anon_sym_PIPE_PIPE),
	331:  uint16(anon_sym_LBRACK),
	332:  uint16(anon_sym_DOT),
	333:  uint16(anon_sym_DQUOTE),
	334:  uint16(sym_integer),
	335:  uint16(4),
	336:  uint16(3),
	337:  uint16(1),
	338:  uint16(sym_comment),
	339:  uint16(73),
	340:  uint16(1),
	341:  uint16(sym_block),
	342:  uint16(159),
	343:  uint16(10),
	344:  uint16(anon_sym_import),
	345:  uint16(anon_sym_if),
	346:  uint16(anon_sym_foreach),
	347:  uint16(anon_sym_BANG),
	348:  uint16(anon_sym_DASH),
	349:  uint16(anon_sym_LT),
	350:  uint16(anon_sym_GT),
	351:  uint16(anon_sym_true),
	352:  uint16(anon_sym_false),
	353:  uint16(sym_identifier),
	354:  uint16(157),
	355:  uint16(14),
	356:  uint16(anon_sym_LPAREN),
	357:  uint16(anon_sym_LBRACE),
	358:  uint16(anon_sym_RBRACE),
	359:  uint16(anon_sym_PLUS),
	360:  uint16(anon_sym_LT_EQ),
	361:  uint16(anon_sym_GT_EQ),
	362:  uint16(anon_sym_EQ_EQ),
	363:  uint16(anon_sym_BANG_EQ),
	364:  uint16(anon_sym_AMP_AMP),
	365:  uint16(anon_sym_PIPE_PIPE),
	366:  uint16(anon_sym_LBRACK),
	367:  uint16(anon_sym_DOT),
	368:  uint16(anon_sym_DQUOTE),
	369:  uint16(sym_integer),
	370:  uint16(3),
	371:  uint16(3),
	372:  uint16(1),
	373:  uint16(sym_comment),
	374:  uint16(161),
	375:  uint16(11),
	376:  uint16(anon_sym_import),
	377:  uint16(anon_sym_if),
	378:  uint16(anon_sym_else),
	379:  uint16(anon_sym_foreach),
	380:  uint16(anon_sym_BANG),
	381:  uint16(anon_sym_DASH),
	382:  uint16(anon_sym_LT),
	383:  uint16(anon_sym_GT),
	384:  uint16(anon_sym_true),
	385:  uint16(anon_sym_false),
	386:  uint16(sym_identifier),
	387:  uint16(163),
	388:  uint16(14),
	389:  uint16(anon_sym_LPAREN),
	390:  uint16(anon_sym_LBRACE),
	391:  uint16(anon_sym_RBRACE),
	392:  uint16(anon_sym_PLUS),
	393:  uint16(anon_sym_LT_EQ),
	394:  uint16(anon_sym_GT_EQ),
	395:  uint16(anon_sym_EQ_EQ),
	396:  uint16(anon_sym_BANG_EQ),
	397:  uint16(anon_sym_AMP_AMP),
	398:  uint16(anon_sym_PIPE_PIPE),
	399:  uint16(anon_sym_LBRACK),
	400:  uint16(anon_sym_DOT),
	401:  uint16(anon_sym_DQUOTE),
	402:  uint16(sym_integer),
	403:  uint16(4),
	404:  uint16(3),
	405:  uint16(1),
	406:  uint16(sym_comment),
	407:  uint16(32),
	408:  uint16(1),
	409:  uint16(sym_block),
	410:  uint16(167),
	411:  uint16(10),
	412:  uint16(anon_sym_import),
	413:  uint16(anon_sym_if),
	414:  uint16(anon_sym_foreach),
	415:  uint16(anon_sym_BANG),
	416:  uint16(anon_sym_DASH),
	417:  uint16(anon_sym_LT),
	418:  uint16(anon_sym_GT),
	419:  uint16(anon_sym_true),
	420:  uint16(anon_sym_false),
	421:  uint16(sym_identifier),
	422:  uint16(165),
	423:  uint16(14),
	425:  uint16(anon_sym_LPAREN),
	426:  uint16(anon_sym_LBRACE),
	427:  uint16(anon_sym_PLUS),
	428:  uint16(anon_sym_LT_EQ),
	429:  uint16(anon_sym_GT_EQ),
	430:  uint16(anon_sym_EQ_EQ),
	431:  uint16(anon_sym_BANG_EQ),
	432:  uint16(anon_sym_AMP_AMP),
	433:  uint16(anon_sym_PIPE_PIPE),
	434:  uint16(anon_sym_LBRACK),
	435:  uint16(anon_sym_DOT),
	436:  uint16(anon_sym_DQUOTE),
	437:  uint16(sym_integer),
	438:  uint16(4),
	439:  uint16(3),
	440:  uint16(1),
	441:  uint16(sym_comment),
	442:  uint16(70),
	443:  uint16(1),
	444:  uint16(sym_block),
	445:  uint16(169),
	446:  uint16(10),
	447:  uint16(anon_sym_import),
	448:  uint16(anon_sym_if),
	449:  uint16(anon_sym_foreach),
	450:  uint16(anon_sym_BANG),
	451:  uint16(anon_sym_DASH),
	452:  uint16(anon_sym_LT),
	453:  uint16(anon_sym_GT),
	454:  uint16(anon_sym_true),
	455:  uint16(anon_sym_false),
	456:  uint16(sym_identifier),
	457:  uint16(171),
	458:  uint16(14),
	459:  uint16(anon_sym_LPAREN),
	460:  uint16(anon_sym_LBRACE),
	461:  uint16(anon_sym_RBRACE),
	462:  uint16(anon_sym_PLUS),
	463:  uint16(anon_sym_LT_EQ),
	464:  uint16(anon_sym_GT_EQ),
	465:  uint16(anon_sym_EQ_EQ),
	466:  uint16(anon_sym_BANG_EQ),
	467:  uint16(anon_sym_AMP_AMP),
	468:  uint16(anon_sym_PIPE_PIPE),
	469:  uint16(anon_sym_LBRACK),
	470:  uint16(anon_sym_DOT),
	471:  uint16(anon_sym_DQUOTE),
	472:  uint16(sym_integer),
	473:  uint16(3),
	474:  uint16(3),
	475:  uint16(1),
	476:  uint16(sym_comment),
	477:  uint16(161),
	478:  uint16(11),
	479:  uint16(anon_sym_import),
	480:  uint16(anon_sym_if),
	481:  uint16(anon_sym_else),
	482:  uint16(anon_sym_foreach),
	483:  uint16(anon_sym_BANG),
	484:  uint16(anon_sym_DASH),
	485:  uint16(anon_sym_LT),
	486:  uint16(anon_sym_GT),
	487:  uint16(anon_sym_true),
	488:  uint16(anon_sym_false),
	489:  uint16(sym_identifier),
	490:  uint16(163),
	491:  uint16(14),
	493:  uint16(anon_sym_LPAREN),
	494:  uint16(anon_sym_LBRACE),
	495:  uint16(anon_sym_PLUS),
	496:  uint16(anon_sym_LT_EQ),
	497:  uint16(anon_sym_GT_EQ),
	498:  uint16(anon_sym_EQ_EQ),
	499:  uint16(anon_sym_BANG_EQ),
	500:  uint16(anon_sym_AMP_AMP),
	501:  uint16(anon_sym_PIPE_PIPE),
	502:  uint16(anon_sym_LBRACK),
	503:  uint16(anon_sym_DOT),
	504:  uint16(anon_sym_DQUOTE),
	505:  uint16(sym_integer),
	506:  uint16(4),
	507:  uint16(3),
	508:  uint16(1),
	509:  uint16(sym_comment),
	510:  uint16(56),
	511:  uint16(1),
	512:  uint16(sym_block),
	513:  uint16(169),
	514:  uint16(10),
	515:  uint16(anon_sym_import),
	516:  uint16(anon_sym_if),
	517:  uint16(anon_sym_foreach),
	518:  uint16(anon_sym_BANG),
	519:  uint16(anon_sym_DASH),
	520:  uint16(anon_sym_LT),
	521:  uint16(anon_sym_GT),
	522:  uint16(anon_sym_true),
	523:  uint16(anon_sym_false),
	524:  uint16(sym_identifier),
	525:  uint16(171),
	526:  uint16(14),
	528:  uint16(anon_sym_LPAREN),
	529:  uint16(anon_sym_LBRACE),
	530:  uint16(anon_sym_PLUS),
	531:  uint16(anon_sym_LT_EQ),
	532:  uint16(anon_sym_GT_EQ),
	533:  uint16(anon_sym_EQ_EQ),
	534:  uint16(anon_sym_BANG_EQ),
	535:  uint16(anon_sym_AMP_AMP),
	536:  uint16(anon_sym_PIPE_PIPE),
	537:  uint16(anon_sym_LBRACK),
	538:  uint16(anon_sym_DOT),
	539:  uint16(anon_sym_DQUOTE),
	540:  uint16(sym_integer),
	541:  uint16(4),
	542:  uint16(3),
	543:  uint16(1),
	544:  uint16(sym_comment),
	545:  uint16(68),
	546:  uint16(1),
	547:  uint16(sym_block),
	548:  uint16(167),
	549:  uint16(10),
	550:  uint16(anon_sym_import),
	551:  uint16(anon_sym_if),
	552:  uint16(anon_sym_foreach),
	553:  uint16(anon_sym_BANG),
	554:  uint16(anon_sym_DASH),
	555:  uint16(anon_sym_LT),
	556:  uint16(anon_sym_GT),
	557:  uint16(anon_sym_true),
	558:  uint16(anon_sym_false),
	559:  uint16(sym_identifier),
	560:  uint16(165),
	561:  uint16(14),
	562:  uint16(anon_sym_LPAREN),
	563:  uint16(anon_sym_LBRACE),
	564:  uint16(anon_sym_RBRACE),
	565:  uint16(anon_sym_PLUS),
	566:  uint16(anon_sym_LT_EQ),
	567:  uint16(anon_sym_GT_EQ),
	568:  uint16(anon_sym_EQ_EQ),
	569:  uint16(anon_sym_BANG_EQ),
	570:  uint16(anon_sym_AMP_AMP),
	571:  uint16(anon_sym_PIPE_PIPE),
	572:  uint16(anon_sym_LBRACK),
	573:  uint16(anon_sym_DOT),
	574:  uint16(anon_sym_DQUOTE),
	575:  uint16(sym_integer),
	576:  uint16(3),
	577:  uint16(3),
	578:  uint16(1),
	579:  uint16(sym_comment),
	580:  uint16(175),
	581:  uint16(11),
	582:  uint16(anon_sym_import),
	583:  uint16(anon_sym_if),
	584:  uint16(anon_sym_else),
	585:  uint16(anon_sym_foreach),
	586:  uint16(anon_sym_BANG),
	587:  uint16(anon_sym_DASH),
	588:  uint16(anon_sym_LT),
	589:  uint16(anon_sym_GT),
	590:  uint16(anon_sym_true),
	591:  uint16(anon_sym_false),
	592:  uint16(sym_identifier),
	593:  uint16(173),
	594:  uint16(14),
	596:  uint16(anon_sym_LPAREN),
	597:  uint16(anon_sym_LBRACE),
	598:  uint16(anon_sym_PLUS),
	599:  uint16(anon_sym_LT_EQ),
	600:  uint16(anon_sym_GT_EQ),
	601:  uint16(anon_sym_EQ_EQ),
	602:  uint16(anon_sym_BANG_EQ),
	603:  uint16(anon_sym_AMP_AMP),
	604:  uint16(anon_sym_PIPE_PIPE),
	605:  uint16(anon_sym_LBRACK),
	606:  uint16(anon_sym_DOT),
	607:  uint16(anon_sym_DQUOTE),
	608:  uint16(sym_integer),
	609:  uint16(4),
	610:  uint16(3),
	611:  uint16(1),
	612:  uint16(sym_comment),
	613:  uint16(74),
	614:  uint16(1),
	615:  uint16(sym_block),
	616:  uint16(179),
	617:  uint16(10),
	618:  uint16(anon_sym_import),
	619:  uint16(anon_sym_if),
	620:  uint16(anon_sym_foreach),
	621:  uint16(anon_sym_BANG),
	622:  uint16(anon_sym_DASH),
	623:  uint16(anon_sym_LT),
	624:  uint16(anon_sym_GT),
	625:  uint16(anon_sym_true),
	626:  uint16(anon_sym_false),
	627:  uint16(sym_identifier),
	628:  uint16(177),
	629:  uint16(14),
	631:  uint16(anon_sym_LPAREN),
	632:  uint16(anon_sym_LBRACE),
	633:  uint16(anon_sym_PLUS),
	634:  uint16(anon_sym_LT_EQ),
	635:  uint16(anon_sym_GT_EQ),
	636:  uint16(anon_sym_EQ_EQ),
	637:  uint16(anon_sym_BANG_EQ),
	638:  uint16(anon_sym_AMP_AMP),
	639:  uint16(anon_sym_PIPE_PIPE),
	640:  uint16(anon_sym_LBRACK),
	641:  uint16(anon_sym_DOT),
	642:  uint16(anon_sym_DQUOTE),
	643:  uint16(sym_integer),
	644:  uint16(4),
	645:  uint16(3),
	646:  uint16(1),
	647:  uint16(sym_comment),
	648:  uint16(57),
	649:  uint16(1),
	650:  uint16(sym_block),
	651:  uint16(179),
	652:  uint16(10),
	653:  uint16(anon_sym_import),
	654:  uint16(anon_sym_if),
	655:  uint16(anon_sym_foreach),
	656:  uint16(anon_sym_BANG),
	657:  uint16(anon_sym_DASH),
	658:  uint16(anon_sym_LT),
	659:  uint16(anon_sym_GT),
	660:  uint16(anon_sym_true),
	661:  uint16(anon_sym_false),
	662:  uint16(sym_identifier),
	663:  uint16(177),
	664:  uint16(14),
	665:  uint16(anon_sym_LPAREN),
	666:  uint16(anon_sym_LBRACE),
	667:  uint16(anon_sym_RBRACE),
	668:  uint16(anon_sym_PLUS),
	669:  uint16(anon_sym_LT_EQ),
	670:  uint16(anon_sym_GT_EQ),
	671:  uint16(anon_sym_EQ_EQ),
	672:  uint16(anon_sym_BANG_EQ),
	673:  uint16(anon_sym_AMP_AMP),
	674:  uint16(anon_sym_PIPE_PIPE),
	675:  uint16(anon_sym_LBRACK),
	676:  uint16(anon_sym_DOT),
	677:  uint16(anon_sym_DQUOTE),
	678:  uint16(sym_integer),
	679:  uint16(3),
	680:  uint16(3),
	681:  uint16(1),
	682:  uint16(sym_comment),
	683:  uint16(175),
	684:  uint16(11),
	685:  uint16(anon_sym_import),
	686:  uint16(anon_sym_if),
	687:  uint16(anon_sym_else),
	688:  uint16(anon_sym_foreach),
	689:  uint16(anon_sym_BANG),
	690:  uint16(anon_sym_DASH),
	691:  uint16(anon_sym_LT),
	692:  uint16(anon_sym_GT),
	693:  uint16(anon_sym_true),
	694:  uint16(anon_sym_false),
	695:  uint16(sym_identifier),
	696:  uint16(173),
	697:  uint16(14),
	698:  uint16(anon_sym_LPAREN),
	699:  uint16(anon_sym_LBRACE),
	700:  uint16(anon_sym_RBRACE),
	701:  uint16(anon_sym_PLUS),
	702:  uint16(anon_sym_LT_EQ),
	703:  uint16(anon_sym_GT_EQ),
	704:  uint16(anon_sym_EQ_EQ),
	705:  uint16(anon_sym_BANG_EQ),
	706:  uint16(anon_sym_AMP_AMP),
	707:  uint16(anon_sym_PIPE_PIPE),
	708:  uint16(anon_sym_LBRACK),
	709:  uint16(anon_sym_DOT),
	710:  uint16(anon_sym_DQUOTE),
	711:  uint16(sym_integer),
	712:  uint16(4),
	713:  uint16(3),
	714:  uint16(1),
	715:  uint16(sym_comment),
	716:  uint16(141),
	717:  uint16(1),
	718:  uint16(anon_sym_LPAREN),
	719:  uint16(139),
	720:  uint16(10),
	721:  uint16(anon_sym_import),
	722:  uint16(anon_sym_if),
	723:  uint16(anon_sym_foreach),
	724:  uint16(anon_sym_BANG),
	725:  uint16(anon_sym_DASH),
	726:  uint16(anon_sym_LT),
	727:  uint16(anon_sym_GT),
	728:  uint16(anon_sym_true),
	729:  uint16(anon_sym_false),
	730:  uint16(sym_identifier),
	731:  uint16(137),
	732:  uint16(13),
	734:  uint16(anon_sym_LBRACE),
	735:  uint16(anon_sym_PLUS),
	736:  uint16(anon_sym_LT_EQ),
	737:  uint16(anon_sym_GT_EQ),
	738:  uint16(anon_sym_EQ_EQ),
	739:  uint16(anon_sym_BANG_EQ),
	740:  uint16(anon_sym_AMP_AMP),
	741:  uint16(anon_sym_PIPE_PIPE),
	742:  uint16(anon_sym_LBRACK),
	743:  uint16(anon_sym_DOT),
	744:  uint16(anon_sym_DQUOTE),
	745:  uint16(sym_integer),
	746:  uint16(3),
	747:  uint16(3),
	748:  uint16(1),
	749:  uint16(sym_comment),
	750:  uint16(159),
	751:  uint16(10),
	752:  uint16(anon_sym_import),
	753:  uint16(anon_sym_if),
	754:  uint16(anon_sym_foreach),
	755:  uint16(anon_sym_BANG),
	756:  uint16(anon_sym_DASH),
	757:  uint16(anon_sym_LT),
	758:  uint16(anon_sym_GT),
	759:  uint16(anon_sym_true),
	760:  uint16(anon_sym_false),
	761:  uint16(sym_identifier),
	762:  uint16(157),
	763:  uint16(14),
	765:  uint16(anon_sym_LPAREN),
	766:  uint16(anon_sym_LBRACE),
	767:  uint16(anon_sym_PLUS),
	768:  uint16(anon_sym_LT_EQ),
	769:  uint16(anon_sym_GT_EQ),
	770:  uint16(anon_sym_EQ_EQ),
	771:  uint16(anon_sym_BANG_EQ),
	772:  uint16(anon_sym_AMP_AMP),
	773:  uint16(anon_sym_PIPE_PIPE),
	774:  uint16(anon_sym_LBRACK),
	775:  uint16(anon_sym_DOT),
	776:  uint16(anon_sym_DQUOTE),
	777:  uint16(sym_integer),
	778:  uint16(3),
	779:  uint16(3),
	780:  uint16(1),
	781:  uint16(sym_comment),
	782:  uint16(181),
	783:  uint16(10),
	784:  uint16(anon_sym_import),
	785:  uint16(anon_sym_if),
	786:  uint16(anon_sym_foreach),
	787:  uint16(anon_sym_BANG),
	788:  uint16(anon_sym_DASH),
	789:  uint16(anon_sym_LT),
	790:  uint16(anon_sym_GT),
	791:  uint16(anon_sym_true),
	792:  uint16(anon_sym_false),
	793:  uint16(sym_identifier),
	794:  uint16(183),
	795:  uint16(14),
	796:  uint16(anon_sym_LPAREN),
	797:  uint16(anon_sym_LBRACE),
	798:  uint16(anon_sym_RBRACE),
	799:  uint16(anon_sym_PLUS),
	800:  uint16(anon_sym_LT_EQ),
	801:  uint16(anon_sym_GT_EQ),
	802:  uint16(anon_sym_EQ_EQ),
	803:  uint16(anon_sym_BANG_EQ),
	804:  uint16(anon_sym_AMP_AMP),
	805:  uint16(anon_sym_PIPE_PIPE),
	806:  uint16(anon_sym_LBRACK),
	807:  uint16(anon_sym_DOT),
	808:  uint16(anon_sym_DQUOTE),
	809:  uint16(sym_integer),
	810:  uint16(3),
	811:  uint16(3),
	812:  uint16(1),
	813:  uint16(sym_comment),
	814:  uint16(185),
	815:  uint16(10),
	816:  uint16(anon_sym_import),
	817:  uint16(anon_sym_if),
	818:  uint16(anon_sym_foreach),
	819:  uint16(anon_sym_BANG),
	820:  uint16(anon_sym_DASH),
	821:  uint16(anon_sym_LT),
	822:  uint16(anon_sym_GT),
	823:  uint16(anon_sym_true),
	824:  uint16(anon_sym_false),
	825:  uint16(sym_identifier),
	826:  uint16(187),
	827:  uint16(14),
	828:  uint16(anon_sym_LPAREN),
	829:  uint16(anon_sym_LBRACE),
	830:  uint16(anon_sym_RBRACE),
	831:  uint16(anon_sym_PLUS),
	832:  uint16(anon_sym_LT_EQ),
	833:  uint16(anon_sym_GT_EQ),
	834:  uint16(anon_sym_EQ_EQ),
	835:  uint16(anon_sym_BANG_EQ),
	836:  uint16(anon_sym_AMP_AMP),
	837:  uint16(anon_sym_PIPE_PIPE),
	838:  uint16(anon_sym_LBRACK),
	839:  uint16(anon_sym_DOT),
	840:  uint16(anon_sym_DQUOTE),
	841:  uint16(sym_integer),
	842:  uint16(3),
	843:  uint16(3),
	844:  uint16(1),
	845:  uint16(sym_comment),
	846:  uint16(189),
	847:  uint16(10),
	848:  uint16(anon_sym_import),
	849:  uint16(anon_sym_if),
	850:  uint16(anon_sym_foreach),
	851:  uint16(anon_sym_BANG),
	852:  uint16(anon_sym_DASH),
	853:  uint16(anon_sym_LT),
	854:  uint16(anon_sym_GT),
	855:  uint16(anon_sym_true),
	856:  uint16(anon_sym_false),
	857:  uint16(sym_identifier),
	858:  uint16(191),
	859:  uint16(14),
	860:  uint16(anon_sym_LPAREN),
	861:  uint16(anon_sym_LBRACE),
	862:  uint16(anon_sym_RBRACE),
	863:  uint16(anon_sym_PLUS),
	864:  uint16(anon_sym_LT_EQ),
	865:  uint16(anon_sym_GT_EQ),
	866:  uint16(anon_sym_EQ_EQ),
	867:  uint16(anon_sym_BANG_EQ),
	868:  uint16(anon_sym_AMP_AMP),
	869:  uint16(anon_sym_PIPE_PIPE),
	870:  uint16(anon_sym_LBRACK),
	871:  uint16(anon_sym_DOT),
	872:  uint16(anon_sym_DQUOTE),
	873:  uint16(sym_integer),
	874:  uint16(3),
	875:  uint16(3),
	876:  uint16(1),
	877:  uint16(sym_comment),
	878:  uint16(195),
	879:  uint16(10),
	880:  uint16(anon_sym_import),
	881:  uint16(anon_sym_if),
	882:  uint16(anon_sym_foreach),
	883:  uint16(anon_sym_BANG),
	884:  uint16(anon_sym_DASH),
	885:  uint16(anon_sym_LT),
	886:  uint16(anon_sym_GT),
	887:  uint16(anon_sym_true),
	888:  uint16(anon_sym_false),
	889:  uint16(sym_identifier),
	890:  uint16(193),
	891:  uint16(14),
	893:  uint16(anon_sym_LPAREN),
	894:  uint16(anon_sym_LBRACE),
	895:  uint16(anon_sym_PLUS),
	896:  uint16(anon_sym_LT_EQ),
	897:  uint16(anon_sym_GT_EQ),
	898:  uint16(anon_sym_EQ_EQ),
	899:  uint16(anon_sym_BANG_EQ),
	900:  uint16(anon_sym_AMP_AMP),
	901:  uint16(anon_sym_PIPE_PIPE),
	902:  uint16(anon_sym_LBRACK),
	903:  uint16(anon_sym_DOT),
	904:  uint16(anon_sym_DQUOTE),
	905:  uint16(sym_integer),
	906:  uint16(3),
	907:  uint16(3),
	908:  uint16(1),
	909:  uint16(sym_comment),
	910:  uint16(189),
	911:  uint16(10),
	912:  uint16(anon_sym_import),
	913:  uint16(anon_sym_if),
	914:  uint16(anon_sym_foreach),
	915:  uint16(anon_sym_BANG),
	916:  uint16(anon_sym_DASH),
	917:  uint16(anon_sym_LT),
	918:  uint16(anon_sym_GT),
	919:  uint16(anon_sym_true),
	920:  uint16(anon_sym_false),
	921:  uint16(sym_identifier),
	922:  uint16(191),
	923:  uint16(14),
	925:  uint16(anon_sym_LPAREN),
	926:  uint16(anon_sym_LBRACE),
	927:  uint16(anon_sym_PLUS),
	928:  uint16(anon_sym_LT_EQ),
	929:  uint16(anon_sym_GT_EQ),
	930:  uint16(anon_sym_EQ_EQ),
	931:  uint16(anon_sym_BANG_EQ),
	932:  uint16(anon_sym_AMP_AMP),
	933:  uint16(anon_sym_PIPE_PIPE),
	934:  uint16(anon_sym_LBRACK),
	935:  uint16(anon_sym_DOT),
	936:  uint16(anon_sym_DQUOTE),
	937:  uint16(sym_integer),
	938:  uint16(3),
	939:  uint16(3),
	940:  uint16(1),
	941:  uint16(sym_comment),
	942:  uint16(195),
	943:  uint16(10),
	944:  uint16(anon_sym_import),
	945:  uint16(anon_sym_if),
	946:  uint16(anon_sym_foreach),
	947:  uint16(anon_sym_BANG),
	948:  uint16(anon_sym_DASH),
	949:  uint16(anon_sym_LT),
	950:  uint16(anon_sym_GT),
	951:  uint16(anon_sym_true),
	952:  uint16(anon_sym_false),
	953:  uint16(sym_identifier),
	954:  uint16(193),
	955:  uint16(14),
	956:  uint16(anon_sym_LPAREN),
	957:  uint16(anon_sym_LBRACE),
	958:  uint16(anon_sym_RBRACE),
	959:  uint16(anon_sym_PLUS),
	960:  uint16(anon_sym_LT_EQ),
	961:  uint16(anon_sym_GT_EQ),
	962:  uint16(anon_sym_EQ_EQ),
	963:  uint16(anon_sym_BANG_EQ),
	964:  uint16(anon_sym_AMP_AMP),
	965:  uint16(anon_sym_PIPE_PIPE),
	966:  uint16(anon_sym_LBRACK),
	967:  uint16(anon_sym_DOT),
	968:  uint16(anon_sym_DQUOTE),
	969:  uint16(sym_integer),
	970:  uint16(3),
	971:  uint16(3),
	972:  uint16(1),
	973:  uint16(sym_comment),
	974:  uint16(185),
	975:  uint16(10),
	976:  uint16(anon_sym_import),
	977:  uint16(anon_sym_if),
	978:  uint16(anon_sym_foreach),
	979:  uint16(anon_sym_BANG),
	980:  uint16(anon_sym_DASH),
	981:  uint16(anon_sym_LT),
	982:  uint16(anon_sym_GT),
	983:  uint16(anon_sym_true),
	984:  uint16(anon_sym_false),
	985:  uint16(sym_identifier),
	986:  uint16(187),
	987:  uint16(14),
	989:  uint16(anon_sym_LPAREN),
	990:  uint16(anon_sym_LBRACE),
	991:  uint16(anon_sym_PLUS),
	992:  uint16(anon_sym_LT_EQ),
	993:  uint16(anon_sym_GT_EQ),
	994:  uint16(anon_sym_EQ_EQ),
	995:  uint16(anon_sym_BANG_EQ),
	996:  uint16(anon_sym_AMP_AMP),
	997:  uint16(anon_sym_PIPE_PIPE),
	998:  uint16(anon_sym_LBRACK),
	999:  uint16(anon_sym_DOT),
	1000: uint16(anon_sym_DQUOTE),
	1001: uint16(sym_integer),
	1002: uint16(4),
	1003: uint16(3),
	1004: uint16(1),
	1005: uint16(sym_comment),
	1006: uint16(151),
	1007: uint16(1),
	1008: uint16(anon_sym_LPAREN),
	1009: uint16(139),
	1010: uint16(10),
	1011: uint16(anon_sym_import),
	1012: uint16(anon_sym_if),
	1013: uint16(anon_sym_foreach),
	1014: uint16(anon_sym_BANG),
	1015: uint16(anon_sym_DASH),
	1016: uint16(anon_sym_LT),
	1017: uint16(anon_sym_GT),
	1018: uint16(anon_sym_true),
	1019: uint16(anon_sym_false),
	1020: uint16(sym_identifier),
	1021: uint16(137),
	1022: uint16(13),
	1023: uint16(anon_sym_LBRACE),
	1024: uint16(anon_sym_RBRACE),
	1025: uint16(anon_sym_PLUS),
	1026: uint16(anon_sym_LT_EQ),
	1027: uint16(anon_sym_GT_EQ),
	1028: uint16(anon_sym_EQ_EQ),
	1029: uint16(anon_sym_BANG_EQ),
	1030: uint16(anon_sym_AMP_AMP),
	1031: uint16(anon_sym_PIPE_PIPE),
	1032: uint16(anon_sym_LBRACK),
	1033: uint16(anon_sym_DOT),
	1034: uint16(anon_sym_DQUOTE),
	1035: uint16(sym_integer),
	1036: uint16(3),
	1037: uint16(3),
	1038: uint16(1),
	1039: uint16(sym_comment),
	1040: uint16(197),
	1041: uint16(10),
	1042: uint16(anon_sym_import),
	1043: uint16(anon_sym_if),
	1044: uint16(anon_sym_foreach),
	1045: uint16(anon_sym_BANG),
	1046: uint16(anon_sym_DASH),
	1047: uint16(anon_sym_LT),
	1048: uint16(anon_sym_GT),
	1049: uint16(anon_sym_true),
	1050: uint16(anon_sym_false),
	1051: uint16(sym_identifier),
	1052: uint16(199),
	1053: uint16(14),
	1054: uint16(anon_sym_LPAREN),
	1055: uint16(anon_sym_LBRACE),
	1056: uint16(anon_sym_RBRACE),
	1057: uint16(anon_sym_PLUS),
	1058: uint16(anon_sym_LT_EQ),
	1059: uint16(anon_sym_GT_EQ),
	1060: uint16(anon_sym_EQ_EQ),
	1061: uint16(anon_sym_BANG_EQ),
	1062: uint16(anon_sym_AMP_AMP),
	1063: uint16(anon_sym_PIPE_PIPE),
	1064: uint16(anon_sym_LBRACK),
	1065: uint16(anon_sym_DOT),
	1066: uint16(anon_sym_DQUOTE),
	1067: uint16(sym_integer),
	1068: uint16(3),
	1069: uint16(3),
	1070: uint16(1),
	1071: uint16(sym_comment),
	1072: uint16(201),
	1073: uint16(10),
	1074: uint16(anon_sym_import),
	1075: uint16(anon_sym_if),
	1076: uint16(anon_sym_foreach),
	1077: uint16(anon_sym_BANG),
	1078: uint16(anon_sym_DASH),
	1079: uint16(anon_sym_LT),
	1080: uint16(anon_sym_GT),
	1081: uint16(anon_sym_true),
	1082: uint16(anon_sym_false),
	1083: uint16(sym_identifier),
	1084: uint16(203),
	1085: uint16(14),
	1086: uint16(anon_sym_LPAREN),
	1087: uint16(anon_sym_LBRACE),
	1088: uint16(anon_sym_RBRACE),
	1089: uint16(anon_sym_PLUS),
	1090: uint16(anon_sym_LT_EQ),
	1091: uint16(anon_sym_GT_EQ),
	1092: uint16(anon_sym_EQ_EQ),
	1093: uint16(anon_sym_BANG_EQ),
	1094: uint16(anon_sym_AMP_AMP),
	1095: uint16(anon_sym_PIPE_PIPE),
	1096: uint16(anon_sym_LBRACK),
	1097: uint16(anon_sym_DOT),
	1098: uint16(anon_sym_DQUOTE),
	1099: uint16(sym_integer),
	1100: uint16(3),
	1101: uint16(3),
	1102: uint16(1),
	1103: uint16(sym_comment),
	1104: uint16(139),
	1105: uint16(10),
	1106: uint16(anon_sym_import),
	1107: uint16(anon_sym_if),
	1108: uint16(anon_sym_foreach),
	1109: uint16(anon_sym_BANG),
	1110: uint16(anon_sym_DASH),
	1111: uint16(anon_sym_LT),
	1112: uint16(anon_sym_GT),
	1113: uint16(anon_sym_true),
	1114: uint16(anon_sym_false),
	1115: uint16(sym_identifier),
	1116: uint16(137),
	1117: uint16(14),
	1118: uint16(anon_sym_LPAREN),
	1119: uint16(anon_sym_LBRACE),
	1120: uint16(anon_sym_RBRACE),
	1121: uint16(anon_sym_PLUS),
	1122: uint16(anon_sym_LT_EQ),
	1123: uint16(anon_sym_GT_EQ),
	1124: uint16(anon_sym_EQ_EQ),
	1125: uint16(anon_sym_BANG_EQ),
	1126: uint16(anon_sym_AMP_AMP),
	1127: uint16(anon_sym_PIPE_PIPE),
	1128: uint16(anon_sym_LBRACK),
	1129: uint16(anon_sym_DOT),
	1130: uint16(anon_sym_DQUOTE),
	1131: uint16(sym_integer),
	1132: uint16(10),
	1133: uint16(3),
	1134: uint16(1),
	1135: uint16(sym_comment),
	1136: uint16(215),
	1137: uint16(1),
	1138: uint16(anon_sym_AMP_AMP),
	1139: uint16(217),
	1140: uint16(1),
	1141: uint16(anon_sym_PIPE_PIPE),
	1142: uint16(219),
	1143: uint16(1),
	1144: uint16(anon_sym_LBRACK),
	1145: uint16(221),
	1146: uint16(1),
	1147: uint16(anon_sym_DOT),
	1148: uint16(213),
	1149: uint16(2),
	1150: uint16(anon_sym_EQ_EQ),
	1151: uint16(anon_sym_BANG_EQ),
	1152: uint16(209),
	1153: uint16(3),
	1154: uint16(anon_sym_PLUS),
	1155: uint16(anon_sym_LT_EQ),
	1156: uint16(anon_sym_GT_EQ),
	1157: uint16(211),
	1158: uint16(3),
	1159: uint16(anon_sym_DASH),
	1160: uint16(anon_sym_LT),
	1161: uint16(anon_sym_GT),
	1162: uint16(207),
	1163: uint16(5),
	1164: uint16(anon_sym_LPAREN),
	1165: uint16(anon_sym_LBRACE),
	1166: uint16(anon_sym_RBRACE),
	1167: uint16(anon_sym_DQUOTE),
	1168: uint16(sym_integer),
	1169: uint16(205),
	1170: uint16(7),
	1171: uint16(anon_sym_import),
	1172: uint16(anon_sym_if),
	1173: uint16(anon_sym_foreach),
	1174: uint16(anon_sym_BANG),
	1175: uint16(anon_sym_true),
	1176: uint16(anon_sym_false),
	1177: uint16(sym_identifier),
	1178: uint16(3),
	1179: uint16(3),
	1180: uint16(1),
	1181: uint16(sym_comment),
	1182: uint16(223),
	1183: uint16(10),
	1184: uint16(anon_sym_import),
	1185: uint16(anon_sym_if),
	1186: uint16(anon_sym_foreach),
	1187: uint16(anon_sym_BANG),
	1188: uint16(anon_sym_DASH),
	1189: uint16(anon_sym_LT),
	1190: uint16(anon_sym_GT),
	1191: uint16(anon_sym_true),
	1192: uint16(anon_sym_false),
	1193: uint16(sym_identifier),
	1194: uint16(225),
	1195: uint16(14),
	1196: uint16(anon_sym_LPAREN),
	1197: uint16(anon_sym_LBRACE),
	1198: uint16(anon_sym_RBRACE),
	1199: uint16(anon_sym_PLUS),
	1200: uint16(anon_sym_LT_EQ),
	1201: uint16(anon_sym_GT_EQ),
	1202: uint16(anon_sym_EQ_EQ),
	1203: uint16(anon_sym_BANG_EQ),
	1204: uint16(anon_sym_AMP_AMP),
	1205: uint16(anon_sym_PIPE_PIPE),
	1206: uint16(anon_sym_LBRACK),
	1207: uint16(anon_sym_DOT),
	1208: uint16(anon_sym_DQUOTE),
	1209: uint16(sym_integer),
	1210: uint16(5),
	1211: uint16(3),
	1212: uint16(1),
	1213: uint16(sym_comment),
	1214: uint16(219),
	1215: uint16(1),
	1216: uint16(anon_sym_LBRACK),
	1217: uint16(221),
	1218: uint16(1),
	1219: uint16(anon_sym_DOT),
	1220: uint16(227),
	1221: uint16(10),
	1222: uint16(anon_sym_import),
	1223: uint16(anon_sym_if),
	1224: uint16(anon_sym_foreach),
	1225: uint16(anon_sym_BANG),
	1226: uint16(anon_sym_DASH),
	1227: uint16(anon_sym_LT),
	1228: uint16(anon_sym_GT),
	1229: uint16(anon_sym_true),
	1230: uint16(anon_sym_false),
	1231: uint16(sym_identifier),
	1232: uint16(229),
	1233: uint16(12),
	1234: uint16(anon_sym_LPAREN),
	1235: uint16(anon_sym_LBRACE),
	1236: uint16(anon_sym_RBRACE),
	1237: uint16(anon_sym_PLUS),
	1238: uint16(anon_sym_LT_EQ),
	1239: uint16(anon_sym_GT_EQ),
	1240: uint16(anon_sym_EQ_EQ),
	1241: uint16(anon_sym_BANG_EQ),
	1242: uint16(anon_sym_AMP_AMP),
	1243: uint16(anon_sym_PIPE_PIPE),
	1244: uint16(anon_sym_DQUOTE),
	1245: uint16(sym_integer),
	1246: uint16(7),
	1247: uint16(3),
	1248: uint16(1),
	1249: uint16(sym_comment),
	1250: uint16(219),
	1251: uint16(1),
	1252: uint16(anon_sym_LBRACK),
	1253: uint16(221),
	1254: uint16(1),
	1255: uint16(anon_sym_DOT),
	1256: uint16(209),
	1257: uint16(3),
	1258: uint16(anon_sym_PLUS),
	1259: uint16(anon_sym_LT_EQ),
	1260: uint16(anon_sym_GT_EQ),
	1261: uint16(211),
	1262: uint16(3),
	1263: uint16(anon_sym_DASH),
	1264: uint16(anon_sym_LT),
	1265: uint16(anon_sym_GT),
	1266: uint16(227),
	1267: uint16(7),
	1268: uint16(anon_sym_import),
	1269: uint16(anon_sym_if),
	1270: uint16(anon_sym_foreach),
	1271: uint16(anon_sym_BANG),
	1272: uint16(anon_sym_true),
	1273: uint16(anon_sym_false),
	1274: uint16(sym_identifier),
	1275: uint16(229),
	1276: uint16(9),
	1277: uint16(anon_sym_LPAREN),
	1278: uint16(anon_sym_LBRACE),
	1279: uint16(anon_sym_RBRACE),
	1280: uint16(anon_sym_EQ_EQ),
	1281: uint16(anon_sym_BANG_EQ),
	1282: uint16(anon_sym_AMP_AMP),
	1283: uint16(anon_sym_PIPE_PIPE),
	1284: uint16(anon_sym_DQUOTE),
	1285: uint16(sym_integer),
	1286: uint16(3),
	1287: uint16(3),
	1288: uint16(1),
	1289: uint16(sym_comment),
	1290: uint16(231),
	1291: uint16(10),
	1292: uint16(anon_sym_import),
	1293: uint16(anon_sym_if),
	1294: uint16(anon_sym_foreach),
	1295: uint16(anon_sym_BANG),
	1296: uint16(anon_sym_DASH),
	1297: uint16(anon_sym_LT),
	1298: uint16(anon_sym_GT),
	1299: uint16(anon_sym_true),
	1300: uint16(anon_sym_false),
	1301: uint16(sym_identifier),
	1302: uint16(233),
	1303: uint16(14),
	1304: uint16(anon_sym_LPAREN),
	1305: uint16(anon_sym_LBRACE),
	1306: uint16(anon_sym_RBRACE),
	1307: uint16(anon_sym_PLUS),
	1308: uint16(anon_sym_LT_EQ),
	1309: uint16(anon_sym_GT_EQ),
	1310: uint16(anon_sym_EQ_EQ),
	1311: uint16(anon_sym_BANG_EQ),
	1312: uint16(anon_sym_AMP_AMP),
	1313: uint16(anon_sym_PIPE_PIPE),
	1314: uint16(anon_sym_LBRACK),
	1315: uint16(anon_sym_DOT),
	1316: uint16(anon_sym_DQUOTE),
	1317: uint16(sym_integer),
	1318: uint16(8),
	1319: uint16(3),
	1320: uint16(1),
	1321: uint16(sym_comment),
	1322: uint16(219),
	1323: uint16(1),
	1324: uint16(anon_sym_LBRACK),
	1325: uint16(221),
	1326: uint16(1),
	1327: uint16(anon_sym_DOT),
	1328: uint16(213),
	1329: uint16(2),
	1330: uint16(anon_sym_EQ_EQ),
	1331: uint16(anon_sym_BANG_EQ),
	1332: uint16(209),
	1333: uint16(3),
	1334: uint16(anon_sym_PLUS),
	1335: uint16(anon_sym_LT_EQ),
	1336: uint16(anon_sym_GT_EQ),
	1337: uint16(211),
	1338: uint16(3),
	1339: uint16(anon_sym_DASH),
	1340: uint16(anon_sym_LT),
	1341: uint16(anon_sym_GT),
	1342: uint16(227),
	1343: uint16(7),
	1344: uint16(anon_sym_import),
	1345: uint16(anon_sym_if),
	1346: uint16(anon_sym_foreach),
	1347: uint16(anon_sym_BANG),
	1348: uint16(anon_sym_true),
	1349: uint16(anon_sym_false),
	1350: uint16(sym_identifier),
	1351: uint16(229),
	1352: uint16(7),
	1353: uint16(anon_sym_LPAREN),
	1354: uint16(anon_sym_LBRACE),
	1355: uint16(anon_sym_RBRACE),
	1356: uint16(anon_sym_AMP_AMP),
	1357: uint16(anon_sym_PIPE_PIPE),
	1358: uint16(anon_sym_DQUOTE),
	1359: uint16(sym_integer),
	1360: uint16(10),
	1361: uint16(3),
	1362: uint16(1),
	1363: uint16(sym_comment),
	1364: uint16(215),
	1365: uint16(1),
	1366: uint16(anon_sym_AMP_AMP),
	1367: uint16(217),
	1368: uint16(1),
	1369: uint16(anon_sym_PIPE_PIPE),
	1370: uint16(219),
	1371: uint16(1),
	1372: uint16(anon_sym_LBRACK),
	1373: uint16(221),
	1374: uint16(1),
	1375: uint16(anon_sym_DOT),
	1376: uint16(213),
	1377: uint16(2),
	1378: uint16(anon_sym_EQ_EQ),
	1379: uint16(anon_sym_BANG_EQ),
	1380: uint16(209),
	1381: uint16(3),
	1382: uint16(anon_sym_PLUS),
	1383: uint16(anon_sym_LT_EQ),
	1384: uint16(anon_sym_GT_EQ),
	1385: uint16(211),
	1386: uint16(3),
	1387: uint16(anon_sym_DASH),
	1388: uint16(anon_sym_LT),
	1389: uint16(anon_sym_GT),
	1390: uint16(237),
	1391: uint16(5),
	1392: uint16(anon_sym_LPAREN),
	1393: uint16(anon_sym_LBRACE),
	1394: uint16(anon_sym_RBRACE),
	1395: uint16(anon_sym_DQUOTE),
	1396: uint16(sym_integer),
	1397: uint16(235),
	1398: uint16(7),
	1399: uint16(anon_sym_import),
	1400: uint16(anon_sym_if),
	1401: uint16(anon_sym_foreach),
	1402: uint16(anon_sym_BANG),
	1403: uint16(anon_sym_true),
	1404: uint16(anon_sym_false),
	1405: uint16(sym_identifier),
	1406: uint16(9),
	1407: uint16(3),
	1408: uint16(1),
	1409: uint16(sym_comment),
	1410: uint16(215),
	1411: uint16(1),
	1412: uint16(anon_sym_AMP_AMP),
	1413: uint16(219),
	1414: uint16(1),
	1415: uint16(anon_sym_LBRACK),
	1416: uint16(221),
	1417: uint16(1),
	1418: uint16(anon_sym_DOT),
	1419: uint16(213),
	1420: uint16(2),
	1421: uint16(anon_sym_EQ_EQ),
	1422: uint16(anon_sym_BANG_EQ),
	1423: uint16(209),
	1424: uint16(3),
	1425: uint16(anon_sym_PLUS),
	1426: uint16(anon_sym_LT_EQ),
	1427: uint16(anon_sym_GT_EQ),
	1428: uint16(211),
	1429: uint16(3),
	1430: uint16(anon_sym_DASH),
	1431: uint16(anon_sym_LT),
	1432: uint16(anon_sym_GT),
	1433: uint16(229),
	1434: uint16(6),
	1435: uint16(anon_sym_LPAREN),
	1436: uint16(anon_sym_LBRACE),
	1437: uint16(anon_sym_RBRACE),
	1438: uint16(anon_sym_PIPE_PIPE),
	1439: uint16(anon_sym_DQUOTE),
	1440: uint16(sym_integer),
	1441: uint16(227),
	1442: uint16(7),
	1443: uint16(anon_sym_import),
	1444: uint16(anon_sym_if),
	1445: uint16(anon_sym_foreach),
	1446: uint16(anon_sym_BANG),
	1447: uint16(anon_sym_true),
	1448: uint16(anon_sym_false),
	1449: uint16(sym_identifier),
	1450: uint16(3),
	1451: uint16(3),
	1452: uint16(1),
	1453: uint16(sym_comment),
	1454: uint16(181),
	1455: uint16(10),
	1456: uint16(anon_sym_import),
	1457: uint16(anon_sym_if),
	1458: uint16(anon_sym_foreach),
	1459: uint16(anon_sym_BANG),
	1460: uint16(anon_sym_DASH),
	1461: uint16(anon_sym_LT),
	1462: uint16(anon_sym_GT),
	1463: uint16(anon_sym_true),
	1464: uint16(anon_sym_false),
	1465: uint16(sym_identifier),
	1466: uint16(183),
	1467: uint16(14),
	1469: uint16(anon_sym_LPAREN),
	1470: uint16(anon_sym_LBRACE),
	1471: uint16(anon_sym_PLUS),
	1472: uint16(anon_sym_LT_EQ),
	1473: uint16(anon_sym_GT_EQ),
	1474: uint16(anon_sym_EQ_EQ),
	1475: uint16(anon_sym_BANG_EQ),
	1476: uint16(anon_sym_AMP_AMP),
	1477: uint16(anon_sym_PIPE_PIPE),
	1478: uint16(anon_sym_LBRACK),
	1479: uint16(anon_sym_DOT),
	1480: uint16(anon_sym_DQUOTE),
	1481: uint16(sym_integer),
	1482: uint16(3),
	1483: uint16(3),
	1484: uint16(1),
	1485: uint16(sym_comment),
	1486: uint16(139),
	1487: uint16(10),
	1488: uint16(anon_sym_import),
	1489: uint16(anon_sym_if),
	1490: uint16(anon_sym_foreach),
	1491: uint16(anon_sym_BANG),
	1492: uint16(anon_sym_DASH),
	1493: uint16(anon_sym_LT),
	1494: uint16(anon_sym_GT),
	1495: uint16(anon_sym_true),
	1496: uint16(anon_sym_false),
	1497: uint16(sym_identifier),
	1498: uint16(137),
	1499: uint16(14),
	1501: uint16(anon_sym_LPAREN),
	1502: uint16(anon_sym_LBRACE),
	1503: uint16(anon_sym_PLUS),
	1504: uint16(anon_sym_LT_EQ),
	1505: uint16(anon_sym_GT_EQ),
	1506: uint16(anon_sym_EQ_EQ),
	1507: uint16(anon_sym_BANG_EQ),
	1508: uint16(anon_sym_AMP_AMP),
	1509: uint16(anon_sym_PIPE_PIPE),
	1510: uint16(anon_sym_LBRACK),
	1511: uint16(anon_sym_DOT),
	1512: uint16(anon_sym_DQUOTE),
	1513: uint16(sym_integer),
	1514: uint16(3),
	1515: uint16(3),
	1516: uint16(1),
	1517: uint16(sym_comment),
	1518: uint16(239),
	1519: uint16(10),
	1520: uint16(anon_sym_import),
	1521: uint16(anon_sym_if),
	1522: uint16(anon_sym_foreach),
	1523: uint16(anon_sym_BANG),
	1524: uint16(anon_sym_DASH),
	1525: uint16(anon_sym_LT),
	1526: uint16(anon_sym_GT),
	1527: uint16(anon_sym_true),
	1528: uint16(anon_sym_false),
	1529: uint16(sym_identifier),
	1530: uint16(241),
	1531: uint16(14),
	1532: uint16(anon_sym_LPAREN),
	1533: uint16(anon_sym_LBRACE),
	1534: uint16(anon_sym_RBRACE),
	1535: uint16(anon_sym_PLUS),
	1536: uint16(anon_sym_LT_EQ),
	1537: uint16(anon_sym_GT_EQ),
	1538: uint16(anon_sym_EQ_EQ),
	1539: uint16(anon_sym_BANG_EQ),
	1540: uint16(anon_sym_AMP_AMP),
	1541: uint16(anon_sym_PIPE_PIPE),
	1542: uint16(anon_sym_LBRACK),
	1543: uint16(anon_sym_DOT),
	1544: uint16(anon_sym_DQUOTE),
	1545: uint16(sym_integer),
	1546: uint16(3),
	1547: uint16(3),
	1548: uint16(1),
	1549: uint16(sym_comment),
	1550: uint16(231),
	1551: uint16(10),
	1552: uint16(anon_sym_import),
	1553: uint16(anon_sym_if),
	1554: uint16(anon_sym_foreach),
	1555: uint16(anon_sym_BANG),
	1556: uint16(anon_sym_DASH),
	1557: uint16(anon_sym_LT),
	1558: uint16(anon_sym_GT),
	1559: uint16(anon_sym_true),
	1560: uint16(anon_sym_false),
	1561: uint16(sym_identifier),
	1562: uint16(233),
	1563: uint16(14),
	1565: uint16(anon_sym_LPAREN),
	1566: uint16(anon_sym_LBRACE),
	1567: uint16(anon_sym_PLUS),
	1568: uint16(anon_sym_LT_EQ),
	1569: uint16(anon_sym_GT_EQ),
	1570: uint16(anon_sym_EQ_EQ),
	1571: uint16(anon_sym_BANG_EQ),
	1572: uint16(anon_sym_AMP_AMP),
	1573: uint16(anon_sym_PIPE_PIPE),
	1574: uint16(anon_sym_LBRACK),
	1575: uint16(anon_sym_DOT),
	1576: uint16(anon_sym_DQUOTE),
	1577: uint16(sym_integer),
	1578: uint16(3),
	1579: uint16(3),
	1580: uint16(1),
	1581: uint16(sym_comment),
	1582: uint16(245),
	1583: uint16(10),
	1584: uint16(anon_sym_import),
	1585: uint16(anon_sym_if),
	1586: uint16(anon_sym_foreach),
	1587: uint16(anon_sym_BANG),
	1588: uint16(anon_sym_DASH),
	1589: uint16(anon_sym_LT),
	1590: uint16(anon_sym_GT),
	1591: uint16(anon_sym_true),
	1592: uint16(anon_sym_false),
	1593: uint16(sym_identifier),
	1594: uint16(243),
	1595: uint16(14),
	1597: uint16(anon_sym_LPAREN),
	1598: uint16(anon_sym_LBRACE),
	1599: uint16(anon_sym_PLUS),
	1600: uint16(anon_sym_LT_EQ),
	1601: uint16(anon_sym_GT_EQ),
	1602: uint16(anon_sym_EQ_EQ),
	1603: uint16(anon_sym_BANG_EQ),
	1604: uint16(anon_sym_AMP_AMP),
	1605: uint16(anon_sym_PIPE_PIPE),
	1606: uint16(anon_sym_LBRACK),
	1607: uint16(anon_sym_DOT),
	1608: uint16(anon_sym_DQUOTE),
	1609: uint16(sym_integer),
	1610: uint16(3),
	1611: uint16(3),
	1612: uint16(1),
	1613: uint16(sym_comment),
	1614: uint16(167),
	1615: uint16(10),
	1616: uint16(anon_sym_import),
	1617: uint16(anon_sym_if),
	1618: uint16(anon_sym_foreach),
	1619: uint16(anon_sym_BANG),
	1620: uint16(anon_sym_DASH),
	1621: uint16(anon_sym_LT),
	1622: uint16(anon_sym_GT),
	1623: uint16(anon_sym_true),
	1624: uint16(anon_sym_false),
	1625: uint16(sym_identifier),
	1626: uint16(165),
	1627: uint16(14),
	1628: uint16(anon_sym_LPAREN),
	1629: uint16(anon_sym_LBRACE),
	1630: uint16(anon_sym_RBRACE),
	1631: uint16(anon_sym_PLUS),
	1632: uint16(anon_sym_LT_EQ),
	1633: uint16(anon_sym_GT_EQ),
	1634: uint16(anon_sym_EQ_EQ),
	1635: uint16(anon_sym_BANG_EQ),
	1636: uint16(anon_sym_AMP_AMP),
	1637: uint16(anon_sym_PIPE_PIPE),
	1638: uint16(anon_sym_LBRACK),
	1639: uint16(anon_sym_DOT),
	1640: uint16(anon_sym_DQUOTE),
	1641: uint16(sym_integer),
	1642: uint16(3),
	1643: uint16(3),
	1644: uint16(1),
	1645: uint16(sym_comment),
	1646: uint16(201),
	1647: uint16(10),
	1648: uint16(anon_sym_import),
	1649: uint16(anon_sym_if),
	1650: uint16(anon_sym_foreach),
	1651: uint16(anon_sym_BANG),
	1652: uint16(anon_sym_DASH),
	1653: uint16(anon_sym_LT),
	1654: uint16(anon_sym_GT),
	1655: uint16(anon_sym_true),
	1656: uint16(anon_sym_false),
	1657: uint16(sym_identifier),
	1658: uint16(203),
	1659: uint16(14),
	1661: uint16(anon_sym_LPAREN),
	1662: uint16(anon_sym_LBRACE),
	1663: uint16(anon_sym_PLUS),
	1664: uint16(anon_sym_LT_EQ),
	1665: uint16(anon_sym_GT_EQ),
	1666: uint16(anon_sym_EQ_EQ),
	1667: uint16(anon_sym_BANG_EQ),
	1668: uint16(anon_sym_AMP_AMP),
	1669: uint16(anon_sym_PIPE_PIPE),
	1670: uint16(anon_sym_LBRACK),
	1671: uint16(anon_sym_DOT),
	1672: uint16(anon_sym_DQUOTE),
	1673: uint16(sym_integer),
	1674: uint16(3),
	1675: uint16(3),
	1676: uint16(1),
	1677: uint16(sym_comment),
	1678: uint16(169),
	1679: uint16(10),
	1680: uint16(anon_sym_import),
	1681: uint16(anon_sym_if),
	1682: uint16(anon_sym_foreach),
	1683: uint16(anon_sym_BANG),
	1684: uint16(anon_sym_DASH),
	1685: uint16(anon_sym_LT),
	1686: uint16(anon_sym_GT),
	1687: uint16(anon_sym_true),
	1688: uint16(anon_sym_false),
	1689: uint16(sym_identifier),
	1690: uint16(171),
	1691: uint16(14),
	1693: uint16(anon_sym_LPAREN),
	1694: uint16(anon_sym_LBRACE),
	1695: uint16(anon_sym_PLUS),
	1696: uint16(anon_sym_LT_EQ),
	1697: uint16(anon_sym_GT_EQ),
	1698: uint16(anon_sym_EQ_EQ),
	1699: uint16(anon_sym_BANG_EQ),
	1700: uint16(anon_sym_AMP_AMP),
	1701: uint16(anon_sym_PIPE_PIPE),
	1702: uint16(anon_sym_LBRACK),
	1703: uint16(anon_sym_DOT),
	1704: uint16(anon_sym_DQUOTE),
	1705: uint16(sym_integer),
	1706: uint16(3),
	1707: uint16(3),
	1708: uint16(1),
	1709: uint16(sym_comment),
	1710: uint16(223),
	1711: uint16(10),
	1712: uint16(anon_sym_import),
	1713: uint16(anon_sym_if),
	1714: uint16(anon_sym_foreach),
	1715: uint16(anon_sym_BANG),
	1716: uint16(anon_sym_DASH),
	1717: uint16(anon_sym_LT),
	1718: uint16(anon_sym_GT),
	1719: uint16(anon_sym_true),
	1720: uint16(anon_sym_false),
	1721: uint16(sym_identifier),
	1722: uint16(225),
	1723: uint16(14),
	1725: uint16(anon_sym_LPAREN),
	1726: uint16(anon_sym_LBRACE),
	1727: uint16(anon_sym_PLUS),
	1728: uint16(anon_sym_LT_EQ),
	1729: uint16(anon_sym_GT_EQ),
	1730: uint16(anon_sym_EQ_EQ),
	1731: uint16(anon_sym_BANG_EQ),
	1732: uint16(anon_sym_AMP_AMP),
	1733: uint16(anon_sym_PIPE_PIPE),
	1734: uint16(anon_sym_LBRACK),
	1735: uint16(anon_sym_DOT),
	1736: uint16(anon_sym_DQUOTE),
	1737: uint16(sym_integer),
	1738: uint16(10),
	1739: uint16(3),
	1740: uint16(1),
	1741: uint16(sym_comment),
	1742: uint16(253),
	1743: uint16(1),
	1744: uint16(anon_sym_AMP_AMP),
	1745: uint16(255),
	1746: uint16(1),
	1747: uint16(anon_sym_PIPE_PIPE),
	1748: uint16(257),
	1749: uint16(1),
	1750: uint16(anon_sym_LBRACK),
	1751: uint16(259),
	1752: uint16(1),
	1753: uint16(anon_sym_DOT),
	1754: uint16(251),
	1755: uint16(2),
	1756: uint16(anon_sym_EQ_EQ),
	1757: uint16(anon_sym_BANG_EQ),
	1758: uint16(247),
	1759: uint16(3),
	1760: uint16(anon_sym_PLUS),
	1761: uint16(anon_sym_LT_EQ),
	1762: uint16(anon_sym_GT_EQ),
	1763: uint16(249),
	1764: uint16(3),
	1765: uint16(anon_sym_DASH),
	1766: uint16(anon_sym_LT),
	1767: uint16(anon_sym_GT),
	1768: uint16(207),
	1769: uint16(5),
	1771: uint16(anon_sym_LPAREN),
	1772: uint16(anon_sym_LBRACE),
	1773: uint16(anon_sym_DQUOTE),
	1774: uint16(sym_integer),
	1775: uint16(205),
	1776: uint16(7),
	1777: uint16(anon_sym_import),
	1778: uint16(anon_sym_if),
	1779: uint16(anon_sym_foreach),
	1780: uint16(anon_sym_BANG),
	1781: uint16(anon_sym_true),
	1782: uint16(anon_sym_false),
	1783: uint16(sym_identifier),
	1784: uint16(5),
	1785: uint16(3),
	1786: uint16(1),
	1787: uint16(sym_comment),
	1788: uint16(257),
	1789: uint16(1),
	1790: uint16(anon_sym_LBRACK),
	1791: uint16(259),
	1792: uint16(1),
	1793: uint16(anon_sym_DOT),
	1794: uint16(227),
	1795: uint16(10),
	1796: uint16(anon_sym_import),
	1797: uint16(anon_sym_if),
	1798: uint16(anon_sym_foreach),
	1799: uint16(anon_sym_BANG),
	1800: uint16(anon_sym_DASH),
	1801: uint16(anon_sym_LT),
	1802: uint16(anon_sym_GT),
	1803: uint16(anon_sym_true),
	1804: uint16(anon_sym_false),
	1805: uint16(sym_identifier),
	1806: uint16(229),
	1807: uint16(12),
	1809: uint16(anon_sym_LPAREN),
	1810: uint16(anon_sym_LBRACE),
	1811: uint16(anon_sym_PLUS),
	1812: uint16(anon_sym_LT_EQ),
	1813: uint16(anon_sym_GT_EQ),
	1814: uint16(anon_sym_EQ_EQ),
	1815: uint16(anon_sym_BANG_EQ),
	1816: uint16(anon_sym_AMP_AMP),
	1817: uint16(anon_sym_PIPE_PIPE),
	1818: uint16(anon_sym_DQUOTE),
	1819: uint16(sym_integer),
	1820: uint16(7),
	1821: uint16(3),
	1822: uint16(1),
	1823: uint16(sym_comment),
	1824: uint16(257),
	1825: uint16(1),
	1826: uint16(anon_sym_LBRACK),
	1827: uint16(259),
	1828: uint16(1),
	1829: uint16(anon_sym_DOT),
	1830: uint16(247),
	1831: uint16(3),
	1832: uint16(anon_sym_PLUS),
	1833: uint16(anon_sym_LT_EQ),
	1834: uint16(anon_sym_GT_EQ),
	1835: uint16(249),
	1836: uint16(3),
	1837: uint16(anon_sym_DASH),
	1838: uint16(anon_sym_LT),
	1839: uint16(anon_sym_GT),
	1840: uint16(227),
	1841: uint16(7),
	1842: uint16(anon_sym_import),
	1843: uint16(anon_sym_if),
	1844: uint16(anon_sym_foreach),
	1845: uint16(anon_sym_BANG),
	1846: uint16(anon_sym_true),
	1847: uint16(anon_sym_false),
	1848: uint16(sym_identifier),
	1849: uint16(229),
	1850: uint16(9),
	1852: uint16(anon_sym_LPAREN),
	1853: uint16(anon_sym_LBRACE),
	1854: uint16(anon_sym_EQ_EQ),
	1855: uint16(anon_sym_BANG_EQ),
	1856: uint16(anon_sym_AMP_AMP),
	1857: uint16(anon_sym_PIPE_PIPE),
	1858: uint16(anon_sym_DQUOTE),
	1859: uint16(sym_integer),
	1860: uint16(8),
	1861: uint16(3),
	1862: uint16(1),
	1863: uint16(sym_comment),
	1864: uint16(257),
	1865: uint16(1),
	1866: uint16(anon_sym_LBRACK),
	1867: uint16(259),
	1868: uint16(1),
	1869: uint16(anon_sym_DOT),
	1870: uint16(251),
	1871: uint16(2),
	1872: uint16(anon_sym_EQ_EQ),
	1873: uint16(anon_sym_BANG_EQ),
	1874: uint16(247),
	1875: uint16(3),
	1876: uint16(anon_sym_PLUS),
	1877: uint16(anon_sym_LT_EQ),
	1878: uint16(anon_sym_GT_EQ),
	1879: uint16(249),
	1880: uint16(3),
	1881: uint16(anon_sym_DASH),
	1882: uint16(anon_sym_LT),
	1883: uint16(anon_sym_GT),
	1884: uint16(227),
	1885: uint16(7),
	1886: uint16(anon_sym_import),
	1887: uint16(anon_sym_if),
	1888: uint16(anon_sym_foreach),
	1889: uint16(anon_sym_BANG),
	1890: uint16(anon_sym_true),
	1891: uint16(anon_sym_false),
	1892: uint16(sym_identifier),
	1893: uint16(229),
	1894: uint16(7),
	1896: uint16(anon_sym_LPAREN),
	1897: uint16(anon_sym_LBRACE),
	1898: uint16(anon_sym_AMP_AMP),
	1899: uint16(anon_sym_PIPE_PIPE),
	1900: uint16(anon_sym_DQUOTE),
	1901: uint16(sym_integer),
	1902: uint16(9),
	1903: uint16(3),
	1904: uint16(1),
	1905: uint16(sym_comment),
	1906: uint16(253),
	1907: uint16(1),
	1908: uint16(anon_sym_AMP_AMP),
	1909: uint16(257),
	1910: uint16(1),
	1911: uint16(anon_sym_LBRACK),
	1912: uint16(259),
	1913: uint16(1),
	1914: uint16(anon_sym_DOT),
	1915: uint16(251),
	1916: uint16(2),
	1917: uint16(anon_sym_EQ_EQ),
	1918: uint16(anon_sym_BANG_EQ),
	1919: uint16(247),
	1920: uint16(3),
	1921: uint16(anon_sym_PLUS),
	1922: uint16(anon_sym_LT_EQ),
	1923: uint16(anon_sym_GT_EQ),
	1924: uint16(249),
	1925: uint16(3),
	1926: uint16(anon_sym_DASH),
	1927: uint16(anon_sym_LT),
	1928: uint16(anon_sym_GT),
	1929: uint16(229),
	1930: uint16(6),
	1932: uint16(anon_sym_LPAREN),
	1933: uint16(anon_sym_LBRACE),
	1934: uint16(anon_sym_PIPE_PIPE),
	1935: uint16(anon_sym_DQUOTE),
	1936: uint16(sym_integer),
	1937: uint16(227),
	1938: uint16(7),
	1939: uint16(anon_sym_import),
	1940: uint16(anon_sym_if),
	1941: uint16(anon_sym_foreach),
	1942: uint16(anon_sym_BANG),
	1943: uint16(anon_sym_true),
	1944: uint16(anon_sym_false),
	1945: uint16(sym_identifier),
	1946: uint16(3),
	1947: uint16(3),
	1948: uint16(1),
	1949: uint16(sym_comment),
	1950: uint16(261),
	1951: uint16(10),
	1952: uint16(anon_sym_import),
	1953: uint16(anon_sym_if),
	1954: uint16(anon_sym_foreach),
	1955: uint16(anon_sym_BANG),
	1956: uint16(anon_sym_DASH),
	1957: uint16(anon_sym_LT),
	1958: uint16(anon_sym_GT),
	1959: uint16(anon_sym_true),
	1960: uint16(anon_sym_false),
	1961: uint16(sym_identifier),
	1962: uint16(263),
	1963: uint16(14),
	1964: uint16(anon_sym_LPAREN),
	1965: uint16(anon_sym_LBRACE),
	1966: uint16(anon_sym_RBRACE),
	1967: uint16(anon_sym_PLUS),
	1968: uint16(anon_sym_LT_EQ),
	1969: uint16(anon_sym_GT_EQ),
	1970: uint16(anon_sym_EQ_EQ),
	1971: uint16(anon_sym_BANG_EQ),
	1972: uint16(anon_sym_AMP_AMP),
	1973: uint16(anon_sym_PIPE_PIPE),
	1974: uint16(anon_sym_LBRACK),
	1975: uint16(anon_sym_DOT),
	1976: uint16(anon_sym_DQUOTE),
	1977: uint16(sym_integer),
	1978: uint16(10),
	1979: uint16(3),
	1980: uint16(1),
	1981: uint16(sym_comment),
	1982: uint16(253),
	1983: uint16(1),
	1984: uint16(anon_sym_AMP_AMP),
	1985: uint16(255),
	1986: uint16(1),
	1987: uint16(anon_sym_PIPE_PIPE),
	1988: uint16(257),
	1989: uint16(1),
	1990: uint16(anon_sym_LBRACK),
	1991: uint16(259),
	1992: uint16(1),
	1993: uint16(anon_sym_DOT),
	1994: uint16(251),
	1995: uint16(2),
	1996: uint16(anon_sym_EQ_EQ),
	1997: uint16(anon_sym_BANG_EQ),
	1998: uint16(247),
	1999: uint16(3),
	2000: uint16(anon_sym_PLUS),
	2001: uint16(anon_sym_LT_EQ),
	2002: uint16(anon_sym_GT_EQ),
	2003: uint16(249),
	2004: uint16(3),
	2005: uint16(anon_sym_DASH),
	2006: uint16(anon_sym_LT),
	2007: uint16(anon_sym_GT),
	2008: uint16(237),
	2009: uint16(5),
	2011: uint16(anon_sym_LPAREN),
	2012: uint16(anon_sym_LBRACE),
	2013: uint16(anon_sym_DQUOTE),
	2014: uint16(sym_integer),
	2015: uint16(235),
	2016: uint16(7),
	2017: uint16(anon_sym_import),
	2018: uint16(anon_sym_if),
	2019: uint16(anon_sym_foreach),
	2020: uint16(anon_sym_BANG),
	2021: uint16(anon_sym_true),
	2022: uint16(anon_sym_false),
	2023: uint16(sym_identifier),
	2024: uint16(3),
	2025: uint16(3),
	2026: uint16(1),
	2027: uint16(sym_comment),
	2028: uint16(159),
	2029: uint16(10),
	2030: uint16(anon_sym_import),
	2031: uint16(anon_sym_if),
	2032: uint16(anon_sym_foreach),
	2033: uint16(anon_sym_BANG),
	2034: uint16(anon_sym_DASH),
	2035: uint16(anon_sym_LT),
	2036: uint16(anon_sym_GT),
	2037: uint16(anon_sym_true),
	2038: uint16(anon_sym_false),
	2039: uint16(sym_identifier),
	2040: uint16(157),
	2041: uint16(14),
	2042: uint16(anon_sym_LPAREN),
	2043: uint16(anon_sym_LBRACE),
	2044: uint16(anon_sym_RBRACE),
	2045: uint16(anon_sym_PLUS),
	2046: uint16(anon_sym_LT_EQ),
	2047: uint16(anon_sym_GT_EQ),
	2048: uint16(anon_sym_EQ_EQ),
	2049: uint16(anon_sym_BANG_EQ),
	2050: uint16(anon_sym_AMP_AMP),
	2051: uint16(anon_sym_PIPE_PIPE),
	2052: uint16(anon_sym_LBRACK),
	2053: uint16(anon_sym_DOT),
	2054: uint16(anon_sym_DQUOTE),
	2055: uint16(sym_integer),
	2056: uint16(3),
	2057: uint16(3),
	2058: uint16(1),
	2059: uint16(sym_comment),
	2060: uint16(239),
	2061: uint16(10),
	2062: uint16(anon_sym_import),
	2063: uint16(anon_sym_if),
	2064: uint16(anon_sym_foreach),
	2065: uint16(anon_sym_BANG),
	2066: uint16(anon_sym_DASH),
	2067: uint16(anon_sym_LT),
	2068: uint16(anon_sym_GT),
	2069: uint16(anon_sym_true),
	2070: uint16(anon_sym_false),
	2071: uint16(sym_identifier),
	2072: uint16(241),
	2073: uint16(14),
	2075: uint16(anon_sym_LPAREN),
	2076: uint16(anon_sym_LBRACE),
	2077: uint16(anon_sym_PLUS),
	2078: uint16(anon_sym_LT_EQ),
	2079: uint16(anon_sym_GT_EQ),
	2080: uint16(anon_sym_EQ_EQ),
	2081: uint16(anon_sym_BANG_EQ),
	2082: uint16(anon_sym_AMP_AMP),
	2083: uint16(anon_sym_PIPE_PIPE),
	2084: uint16(anon_sym_LBRACK),
	2085: uint16(anon_sym_DOT),
	2086: uint16(anon_sym_DQUOTE),
	2087: uint16(sym_integer),
	2088: uint16(3),
	2089: uint16(3),
	2090: uint16(1),
	2091: uint16(sym_comment),
	2092: uint16(245),
	2093: uint16(10),
	2094: uint16(anon_sym_import),
	2095: uint16(anon_sym_if),
	2096: uint16(anon_sym_foreach),
	2097: uint16(anon_sym_BANG),
	2098: uint16(anon_sym_DASH),
	2099: uint16(anon_sym_LT),
	2100: uint16(anon_sym_GT),
	2101: uint16(anon_sym_true),
	2102: uint16(anon_sym_false),
	2103: uint16(sym_identifier),
	2104: uint16(243),
	2105: uint16(14),
	2106: uint16(anon_sym_LPAREN),
	2107: uint16(anon_sym_LBRACE),
	2108: uint16(anon_sym_RBRACE),
	2109: uint16(anon_sym_PLUS),
	2110: uint16(anon_sym_LT_EQ),
	2111: uint16(anon_sym_GT_EQ),
	2112: uint16(anon_sym_EQ_EQ),
	2113: uint16(anon_sym_BANG_EQ),
	2114: uint16(anon_sym_AMP_AMP),
	2115: uint16(anon_sym_PIPE_PIPE),
	2116: uint16(anon_sym_LBRACK),
	2117: uint16(anon_sym_DOT),
	2118: uint16(anon_sym_DQUOTE),
	2119: uint16(sym_integer),
	2120: uint16(3),
	2121: uint16(3),
	2122: uint16(1),
	2123: uint16(sym_comment),
	2124: uint16(261),
	2125: uint16(10),
	2126: uint16(anon_sym_import),
	2127: uint16(anon_sym_if),
	2128: uint16(anon_sym_foreach),
	2129: uint16(anon_sym_BANG),
	2130: uint16(anon_sym_DASH),
	2131: uint16(anon_sym_LT),
	2132: uint16(anon_sym_GT),
	2133: uint16(anon_sym_true),
	2134: uint16(anon_sym_false),
	2135: uint16(sym_identifier),
	2136: uint16(263),
	2137: uint16(14),
	2139: uint16(anon_sym_LPAREN),
	2140: uint16(anon_sym_LBRACE),
	2141: uint16(anon_sym_PLUS),
	2142: uint16(anon_sym_LT_EQ),
	2143: uint16(anon_sym_GT_EQ),
	2144: uint16(anon_sym_EQ_EQ),
	2145: uint16(anon_sym_BANG_EQ),
	2146: uint16(anon_sym_AMP_AMP),
	2147: uint16(anon_sym_PIPE_PIPE),
	2148: uint16(anon_sym_LBRACK),
	2149: uint16(anon_sym_DOT),
	2150: uint16(anon_sym_DQUOTE),
	2151: uint16(sym_integer),
	2152: uint16(3),
	2153: uint16(3),
	2154: uint16(1),
	2155: uint16(sym_comment),
	2156: uint16(197),
	2157: uint16(10),
	2158: uint16(anon_sym_import),
	2159: uint16(anon_sym_if),
	2160: uint16(anon_sym_foreach),
	2161: uint16(anon_sym_BANG),
	2162: uint16(anon_sym_DASH),
	2163: uint16(anon_sym_LT),
	2164: uint16(anon_sym_GT),
	2165: uint16(anon_sym_true),
	2166: uint16(anon_sym_false),
	2167: uint16(sym_identifier),
	2168: uint16(199),
	2169: uint16(14),
	2171: uint16(anon_sym_LPAREN),
	2172: uint16(anon_sym_LBRACE),
	2173: uint16(anon_sym_PLUS),
	2174: uint16(anon_sym_LT_EQ),
	2175: uint16(anon_sym_GT_EQ),
	2176: uint16(anon_sym_EQ_EQ),
	2177: uint16(anon_sym_BANG_EQ),
	2178: uint16(anon_sym_AMP_AMP),
	2179: uint16(anon_sym_PIPE_PIPE),
	2180: uint16(anon_sym_LBRACK),
	2181: uint16(anon_sym_DOT),
	2182: uint16(anon_sym_DQUOTE),
	2183: uint16(sym_integer),
	2184: uint16(3),
	2185: uint16(3),
	2186: uint16(1),
	2187: uint16(sym_comment),
	2188: uint16(169),
	2189: uint16(10),
	2190: uint16(anon_sym_import),
	2191: uint16(anon_sym_if),
	2192: uint16(anon_sym_foreach),
	2193: uint16(anon_sym_BANG),
	2194: uint16(anon_sym_DASH),
	2195: uint16(anon_sym_LT),
	2196: uint16(anon_sym_GT),
	2197: uint16(anon_sym_true),
	2198: uint16(anon_sym_false),
	2199: uint16(sym_identifier),
	2200: uint16(171),
	2201: uint16(14),
	2202: uint16(anon_sym_LPAREN),
	2203: uint16(anon_sym_LBRACE),
	2204: uint16(anon_sym_RBRACE),
	2205: uint16(anon_sym_PLUS),
	2206: uint16(anon_sym_LT_EQ),
	2207: uint16(anon_sym_GT_EQ),
	2208: uint16(anon_sym_EQ_EQ),
	2209: uint16(anon_sym_BANG_EQ),
	2210: uint16(anon_sym_AMP_AMP),
	2211: uint16(anon_sym_PIPE_PIPE),
	2212: uint16(anon_sym_LBRACK),
	2213: uint16(anon_sym_DOT),
	2214: uint16(anon_sym_DQUOTE),
	2215: uint16(sym_integer),
	2216: uint16(3),
	2217: uint16(3),
	2218: uint16(1),
	2219: uint16(sym_comment),
	2220: uint16(167),
	2221: uint16(10),
	2222: uint16(anon_sym_import),
	2223: uint16(anon_sym_if),
	2224: uint16(anon_sym_foreach),
	2225: uint16(anon_sym_BANG),
	2226: uint16(anon_sym_DASH),
	2227: uint16(anon_sym_LT),
	2228: uint16(anon_sym_GT),
	2229: uint16(anon_sym_true),
	2230: uint16(anon_sym_false),
	2231: uint16(sym_identifier),
	2232: uint16(165),
	2233: uint16(14),
	2235: uint16(anon_sym_LPAREN),
	2236: uint16(anon_sym_LBRACE),
	2237: uint16(anon_sym_PLUS),
	2238: uint16(anon_sym_LT_EQ),
	2239: uint16(anon_sym_GT_EQ),
	2240: uint16(anon_sym_EQ_EQ),
	2241: uint16(anon_sym_BANG_EQ),
	2242: uint16(anon_sym_AMP_AMP),
	2243: uint16(anon_sym_PIPE_PIPE),
	2244: uint16(anon_sym_LBRACK),
	2245: uint16(anon_sym_DOT),
	2246: uint16(anon_sym_DQUOTE),
	2247: uint16(sym_integer),
	2248: uint16(13),
	2249: uint16(3),
	2250: uint16(1),
	2251: uint16(sym_comment),
	2252: uint16(265),
	2253: uint16(1),
	2254: uint16(sym_identifier),
	2255: uint16(267),
	2256: uint16(1),
	2257: uint16(anon_sym_LPAREN),
	2258: uint16(269),
	2259: uint16(1),
	2260: uint16(anon_sym_LBRACE),
	2261: uint16(271),
	2262: uint16(1),
	2263: uint16(anon_sym_BANG),
	2264: uint16(273),
	2265: uint16(1),
	2266: uint16(anon_sym_LBRACK),
	2267: uint16(275),
	2268: uint16(1),
	2269: uint16(anon_sym_RBRACK),
	2270: uint16(277),
	2271: uint16(1),
	2272: uint16(anon_sym_DQUOTE),
	2273: uint16(279),
	2274: uint16(1),
	2275: uint16(sym_integer),
	2276: uint16(152),
	2277: uint16(1),
	2278: uint16(sym_expression),
	2279: uint16(281),
	2280: uint16(2),
	2281: uint16(anon_sym_true),
	2282: uint16(anon_sym_false),
	2283: uint16(160),
	2284: uint16(3),
	2285: uint16(sym_primary_expression),
	2286: uint16(sym_unary_expression),
	2287: uint16(sym_binary_expression),
	2288: uint16(163),
	2289: uint16(8),
	2290: uint16(sym_block),
	2291: uint16(sym_call_expression),
	2292: uint16(sym_array_access),
	2293: uint16(sym_scope_access),
	2294: uint16(sym_parenthesized_expression),
	2295: uint16(sym_list),
	2296: uint16(sym_string),
	2297: uint16(sym_boolean),
	2298: uint16(13),
	2299: uint16(3),
	2300: uint16(1),
	2301: uint16(sym_comment),
	2302: uint16(265),
	2303: uint16(1),
	2304: uint16(sym_identifier),
	2305: uint16(267),
	2306: uint16(1),
	2307: uint16(anon_sym_LPAREN),
	2308: uint16(269),
	2309: uint16(1),
	2310: uint16(anon_sym_LBRACE),
	2311: uint16(271),
	2312: uint16(1),
	2313: uint16(anon_sym_BANG),
	2314: uint16(273),
	2315: uint16(1),
	2316: uint16(anon_sym_LBRACK),
	2317: uint16(277),
	2318: uint16(1),
	2319: uint16(anon_sym_DQUOTE),
	2320: uint16(279),
	2321: uint16(1),
	2322: uint16(sym_integer),
	2323: uint16(283),
	2324: uint16(1),
	2325: uint16(anon_sym_RBRACK),
	2326: uint16(141),
	2327: uint16(1),
	2328: uint16(sym_expression),
	2329: uint16(281),
	2330: uint16(2),
	2331: uint16(anon_sym_true),
	2332: uint16(anon_sym_false),
	2333: uint16(160),
	2334: uint16(3),
	2335: uint16(sym_primary_expression),
	2336: uint16(sym_unary_expression),
	2337: uint16(sym_binary_expression),
	2338: uint16(163),
	2339: uint16(8),
	2340: uint16(sym_block),
	2341: uint16(sym_call_expression),
	2342: uint16(sym_array_access),
	2343: uint16(sym_scope_access),
	2344: uint16(sym_parenthesized_expression),
	2345: uint16(sym_list),
	2346: uint16(sym_string),
	2347: uint16(sym_boolean),
	2348: uint16(13),
	2349: uint16(3),
	2350: uint16(1),
	2351: uint16(sym_comment),
	2352: uint16(265),
	2353: uint16(1),
	2354: uint16(sym_identifier),
	2355: uint16(267),
	2356: uint16(1),
	2357: uint16(anon_sym_LPAREN),
	2358: uint16(269),
	2359: uint16(1),
	2360: uint16(anon_sym_LBRACE),
	2361: uint16(271),
	2362: uint16(1),
	2363: uint16(anon_sym_BANG),
	2364: uint16(273),
	2365: uint16(1),
	2366: uint16(anon_sym_LBRACK),
	2367: uint16(277),
	2368: uint16(1),
	2369: uint16(anon_sym_DQUOTE),
	2370: uint16(279),
	2371: uint16(1),
	2372: uint16(sym_integer),
	2373: uint16(285),
	2374: uint16(1),
	2375: uint16(anon_sym_RBRACK),
	2376: uint16(152),
	2377: uint16(1),
	2378: uint16(sym_expression),
	2379: uint16(281),
	2380: uint16(2),
	2381: uint16(anon_sym_true),
	2382: uint16(anon_sym_false),
	2383: uint16(160),
	2384: uint16(3),
	2385: uint16(sym_primary_expression),
	2386: uint16(sym_unary_expression),
	2387: uint16(sym_binary_expression),
	2388: uint16(163),
	2389: uint16(8),
	2390: uint16(sym_block),
	2391: uint16(sym_call_expression),
	2392: uint16(sym_array_access),
	2393: uint16(sym_scope_access),
	2394: uint16(sym_parenthesized_expression),
	2395: uint16(sym_list),
	2396: uint16(sym_string),
	2397: uint16(sym_boolean),
	2398: uint16(13),
	2399: uint16(3),
	2400: uint16(1),
	2401: uint16(sym_comment),
	2402: uint16(265),
	2403: uint16(1),
	2404: uint16(sym_identifier),
	2405: uint16(267),
	2406: uint16(1),
	2407: uint16(anon_sym_LPAREN),
	2408: uint16(269),
	2409: uint16(1),
	2410: uint16(anon_sym_LBRACE),
	2411: uint16(271),
	2412: uint16(1),
	2413: uint16(anon_sym_BANG),
	2414: uint16(273),
	2415: uint16(1),
	2416: uint16(anon_sym_LBRACK),
	2417: uint16(277),
	2418: uint16(1),
	2419: uint16(anon_sym_DQUOTE),
	2420: uint16(279),
	2421: uint16(1),
	2422: uint16(sym_integer),
	2423: uint16(287),
	2424: uint16(1),
	2425: uint16(anon_sym_RPAREN),
	2426: uint16(152),
	2427: uint16(1),
	2428: uint16(sym_expression),
	2429: uint16(281),
	2430: uint16(2),
	2431: uint16(anon_sym_true),
	2432: uint16(anon_sym_false),
	2433: uint16(160),
	2434: uint16(3),
	2435: uint16(sym_primary_expression),
	2436: uint16(sym_unary_expression),
	2437: uint16(sym_binary_expression),
	2438: uint16(163),
	2439: uint16(8),
	2440: uint16(sym_block),
	2441: uint16(sym_call_expression),
	2442: uint16(sym_array_access),
	2443: uint16(sym_scope_access),
	2444: uint16(sym_parenthesized_expression),
	2445: uint16(sym_list),
	2446: uint16(sym_string),
	2447: uint16(sym_boolean),
	2448: uint16(13),
	2449: uint16(3),
	2450: uint16(1),
	2451: uint16(sym_comment),
	2452: uint16(265),
	2453: uint16(1),
	2454: uint16(sym_identifier),
	2455: uint16(267),
	2456: uint16(1),
	2457: uint16(anon_sym_LPAREN),
	2458: uint16(269),
	2459: uint16(1),
	2460: uint16(anon_sym_LBRACE),
	2461: uint16(271),
	2462: uint16(1),
	2463: uint16(anon_sym_BANG),
	2464: uint16(273),
	2465: uint16(1),
	2466: uint16(anon_sym_LBRACK),
	2467: uint16(277),
	2468: uint16(1),
	2469: uint16(anon_sym_DQUOTE),
	2470: uint16(279),
	2471: uint16(1),
	2472: uint16(sym_integer),
	2473: uint16(289),
	2474: uint16(1),
	2475: uint16(anon_sym_RPAREN),
	2476: uint16(152),
	2477: uint16(1),
	2478: uint16(sym_expression),
	2479: uint16(281),
	2480: uint16(2),
	2481: uint16(anon_sym_true),
	2482: uint16(anon_sym_false),
	2483: uint16(160),
	2484: uint16(3),
	2485: uint16(sym_primary_expression),
	2486: uint16(sym_unary_expression),
	2487: uint16(sym_binary_expression),
	2488: uint16(163),
	2489: uint16(8),
	2490: uint16(sym_block),
	2491: uint16(sym_call_expression),
	2492: uint16(sym_array_access),
	2493: uint16(sym_scope_access),
	2494: uint16(sym_parenthesized_expression),
	2495: uint16(sym_list),
	2496: uint16(sym_string),
	2497: uint16(sym_boolean),
	2498: uint16(13),
	2499: uint16(3),
	2500: uint16(1),
	2501: uint16(sym_comment),
	2502: uint16(265),
	2503: uint16(1),
	2504: uint16(sym_identifier),
	2505: uint16(267),
	2506: uint16(1),
	2507: uint16(anon_sym_LPAREN),
	2508: uint16(269),
	2509: uint16(1),
	2510: uint16(anon_sym_LBRACE),
	2511: uint16(271),
	2512: uint16(1),
	2513: uint16(anon_sym_BANG),
	2514: uint16(273),
	2515: uint16(1),
	2516: uint16(anon_sym_LBRACK),
	2517: uint16(277),
	2518: uint16(1),
	2519: uint16(anon_sym_DQUOTE),
	2520: uint16(279),
	2521: uint16(1),
	2522: uint16(sym_integer),
	2523: uint16(291),
	2524: uint16(1),
	2525: uint16(anon_sym_RPAREN),
	2526: uint16(152),
	2527: uint16(1),
	2528: uint16(sym_expression),
	2529: uint16(281),
	2530: uint16(2),
	2531: uint16(anon_sym_true),
	2532: uint16(anon_sym_false),
	2533: uint16(160),
	2534: uint16(3),
	2535: uint16(sym_primary_expression),
	2536: uint16(sym_unary_expression),
	2537: uint16(sym_binary_expression),
	2538: uint16(163),
	2539: uint16(8),
	2540: uint16(sym_block),
	2541: uint16(sym_call_expression),
	2542: uint16(sym_array_access),
	2543: uint16(sym_scope_access),
	2544: uint16(sym_parenthesized_expression),
	2545: uint16(sym_list),
	2546: uint16(sym_string),
	2547: uint16(sym_boolean),
	2548: uint16(13),
	2549: uint16(3),
	2550: uint16(1),
	2551: uint16(sym_comment),
	2552: uint16(265),
	2553: uint16(1),
	2554: uint16(sym_identifier),
	2555: uint16(267),
	2556: uint16(1),
	2557: uint16(anon_sym_LPAREN),
	2558: uint16(269),
	2559: uint16(1),
	2560: uint16(anon_sym_LBRACE),
	2561: uint16(271),
	2562: uint16(1),
	2563: uint16(anon_sym_BANG),
	2564: uint16(273),
	2565: uint16(1),
	2566: uint16(anon_sym_LBRACK),
	2567: uint16(277),
	2568: uint16(1),
	2569: uint16(anon_sym_DQUOTE),
	2570: uint16(279),
	2571: uint16(1),
	2572: uint16(sym_integer),
	2573: uint16(293),
	2574: uint16(1),
	2575: uint16(anon_sym_RBRACK),
	2576: uint16(152),
	2577: uint16(1),
	2578: uint16(sym_expression),
	2579: uint16(281),
	2580: uint16(2),
	2581: uint16(anon_sym_true),
	2582: uint16(anon_sym_false),
	2583: uint16(160),
	2584: uint16(3),
	2585: uint16(sym_primary_expression),
	2586: uint16(sym_unary_expression),
	2587: uint16(sym_binary_expression),
	2588: uint16(163),
	2589: uint16(8),
	2590: uint16(sym_block),
	2591: uint16(sym_call_expression),
	2592: uint16(sym_array_access),
	2593: uint16(sym_scope_access),
	2594: uint16(sym_parenthesized_expression),
	2595: uint16(sym_list),
	2596: uint16(sym_string),
	2597: uint16(sym_boolean),
	2598: uint16(13),
	2599: uint16(3),
	2600: uint16(1),
	2601: uint16(sym_comment),
	2602: uint16(265),
	2603: uint16(1),
	2604: uint16(sym_identifier),
	2605: uint16(267),
	2606: uint16(1),
	2607: uint16(anon_sym_LPAREN),
	2608: uint16(269),
	2609: uint16(1),
	2610: uint16(anon_sym_LBRACE),
	2611: uint16(271),
	2612: uint16(1),
	2613: uint16(anon_sym_BANG),
	2614: uint16(273),
	2615: uint16(1),
	2616: uint16(anon_sym_LBRACK),
	2617: uint16(277),
	2618: uint16(1),
	2619: uint16(anon_sym_DQUOTE),
	2620: uint16(279),
	2621: uint16(1),
	2622: uint16(sym_integer),
	2623: uint16(295),
	2624: uint16(1),
	2625: uint16(anon_sym_RBRACK),
	2626: uint16(152),
	2627: uint16(1),
	2628: uint16(sym_expression),
	2629: uint16(281),
	2630: uint16(2),
	2631: uint16(anon_sym_true),
	2632: uint16(anon_sym_false),
	2633: uint16(160),
	2634: uint16(3),
	2635: uint16(sym_primary_expression),
	2636: uint16(sym_unary_expression),
	2637: uint16(sym_binary_expression),
	2638: uint16(163),
	2639: uint16(8),
	2640: uint16(sym_block),
	2641: uint16(sym_call_expression),
	2642: uint16(sym_array_access),
	2643: uint16(sym_scope_access),
	2644: uint16(sym_parenthesized_expression),
	2645: uint16(sym_list),
	2646: uint16(sym_string),
	2647: uint16(sym_boolean),
	2648: uint16(13),
	2649: uint16(3),
	2650: uint16(1),
	2651: uint16(sym_comment),
	2652: uint16(265),
	2653: uint16(1),
	2654: uint16(sym_identifier),
	2655: uint16(267),
	2656: uint16(1),
	2657: uint16(anon_sym_LPAREN),
	2658: uint16(269),
	2659: uint16(1),
	2660: uint16(anon_sym_LBRACE),
	2661: uint16(271),
	2662: uint16(1),
	2663: uint16(anon_sym_BANG),
	2664: uint16(273),
	2665: uint16(1),
	2666: uint16(anon_sym_LBRACK),
	2667: uint16(277),
	2668: uint16(1),
	2669: uint16(anon_sym_DQUOTE),
	2670: uint16(279),
	2671: uint16(1),
	2672: uint16(sym_integer),
	2673: uint16(297),
	2674: uint16(1),
	2675: uint16(anon_sym_RPAREN),
	2676: uint16(155),
	2677: uint16(1),
	2678: uint16(sym_expression),
	2679: uint16(281),
	2680: uint16(2),
	2681: uint16(anon_sym_true),
	2682: uint16(anon_sym_false),
	2683: uint16(160),
	2684: uint16(3),
	2685: uint16(sym_primary_expression),
	2686: uint16(sym_unary_expression),
	2687: uint16(sym_binary_expression),
	2688: uint16(163),
	2689: uint16(8),
	2690: uint16(sym_block),
	2691: uint16(sym_call_expression),
	2692: uint16(sym_array_access),
	2693: uint16(sym_scope_access),
	2694: uint16(sym_parenthesized_expression),
	2695: uint16(sym_list),
	2696: uint16(sym_string),
	2697: uint16(sym_boolean),
	2698: uint16(13),
	2699: uint16(3),
	2700: uint16(1),
	2701: uint16(sym_comment),
	2702: uint16(265),
	2703: uint16(1),
	2704: uint16(sym_identifier),
	2705: uint16(267),
	2706: uint16(1),
	2707: uint16(anon_sym_LPAREN),
	2708: uint16(269),
	2709: uint16(1),
	2710: uint16(anon_sym_LBRACE),
	2711: uint16(271),
	2712: uint16(1),
	2713: uint16(anon_sym_BANG),
	2714: uint16(273),
	2715: uint16(1),
	2716: uint16(anon_sym_LBRACK),
	2717: uint16(277),
	2718: uint16(1),
	2719: uint16(anon_sym_DQUOTE),
	2720: uint16(279),
	2721: uint16(1),
	2722: uint16(sym_integer),
	2723: uint16(299),
	2724: uint16(1),
	2725: uint16(anon_sym_RPAREN),
	2726: uint16(137),
	2727: uint16(1),
	2728: uint16(sym_expression),
	2729: uint16(281),
	2730: uint16(2),
	2731: uint16(anon_sym_true),
	2732: uint16(anon_sym_false),
	2733: uint16(160),
	2734: uint16(3),
	2735: uint16(sym_primary_expression),
	2736: uint16(sym_unary_expression),
	2737: uint16(sym_binary_expression),
	2738: uint16(163),
	2739: uint16(8),
	2740: uint16(sym_block),
	2741: uint16(sym_call_expression),
	2742: uint16(sym_array_access),
	2743: uint16(sym_scope_access),
	2744: uint16(sym_parenthesized_expression),
	2745: uint16(sym_list),
	2746: uint16(sym_string),
	2747: uint16(sym_boolean),
	2748: uint16(13),
	2749: uint16(3),
	2750: uint16(1),
	2751: uint16(sym_comment),
	2752: uint16(265),
	2753: uint16(1),
	2754: uint16(sym_identifier),
	2755: uint16(267),
	2756: uint16(1),
	2757: uint16(anon_sym_LPAREN),
	2758: uint16(269),
	2759: uint16(1),
	2760: uint16(anon_sym_LBRACE),
	2761: uint16(271),
	2762: uint16(1),
	2763: uint16(anon_sym_BANG),
	2764: uint16(273),
	2765: uint16(1),
	2766: uint16(anon_sym_LBRACK),
	2767: uint16(277),
	2768: uint16(1),
	2769: uint16(anon_sym_DQUOTE),
	2770: uint16(279),
	2771: uint16(1),
	2772: uint16(sym_integer),
	2773: uint16(301),
	2774: uint16(1),
	2775: uint16(anon_sym_RPAREN),
	2776: uint16(152),
	2777: uint16(1),
	2778: uint16(sym_expression),
	2779: uint16(281),
	2780: uint16(2),
	2781: uint16(anon_sym_true),
	2782: uint16(anon_sym_false),
	2783: uint16(160),
	2784: uint16(3),
	2785: uint16(sym_primary_expression),
	2786: uint16(sym_unary_expression),
	2787: uint16(sym_binary_expression),
	2788: uint16(163),
	2789: uint16(8),
	2790: uint16(sym_block),
	2791: uint16(sym_call_expression),
	2792: uint16(sym_array_access),
	2793: uint16(sym_scope_access),
	2794: uint16(sym_parenthesized_expression),
	2795: uint16(sym_list),
	2796: uint16(sym_string),
	2797: uint16(sym_boolean),
	2798: uint16(13),
	2799: uint16(3),
	2800: uint16(1),
	2801: uint16(sym_comment),
	2802: uint16(265),
	2803: uint16(1),
	2804: uint16(sym_identifier),
	2805: uint16(267),
	2806: uint16(1),
	2807: uint16(anon_sym_LPAREN),
	2808: uint16(269),
	2809: uint16(1),
	2810: uint16(anon_sym_LBRACE),
	2811: uint16(271),
	2812: uint16(1),
	2813: uint16(anon_sym_BANG),
	2814: uint16(273),
	2815: uint16(1),
	2816: uint16(anon_sym_LBRACK),
	2817: uint16(277),
	2818: uint16(1),
	2819: uint16(anon_sym_DQUOTE),
	2820: uint16(279),
	2821: uint16(1),
	2822: uint16(sym_integer),
	2823: uint16(303),
	2824: uint16(1),
	2825: uint16(anon_sym_RBRACK),
	2826: uint16(152),
	2827: uint16(1),
	2828: uint16(sym_expression),
	2829: uint16(281),
	2830: uint16(2),
	2831: uint16(anon_sym_true),
	2832: uint16(anon_sym_false),
	2833: uint16(160),
	2834: uint16(3),
	2835: uint16(sym_primary_expression),
	2836: uint16(sym_unary_expression),
	2837: uint16(sym_binary_expression),
	2838: uint16(163),
	2839: uint16(8),
	2840: uint16(sym_block),
	2841: uint16(sym_call_expression),
	2842: uint16(sym_array_access),
	2843: uint16(sym_scope_access),
	2844: uint16(sym_parenthesized_expression),
	2845: uint16(sym_list),
	2846: uint16(sym_string),
	2847: uint16(sym_boolean),
	2848: uint16(13),
	2849: uint16(3),
	2850: uint16(1),
	2851: uint16(sym_comment),
	2852: uint16(265),
	2853: uint16(1),
	2854: uint16(sym_identifier),
	2855: uint16(267),
	2856: uint16(1),
	2857: uint16(anon_sym_LPAREN),
	2858: uint16(269),
	2859: uint16(1),
	2860: uint16(anon_sym_LBRACE),
	2861: uint16(271),
	2862: uint16(1),
	2863: uint16(anon_sym_BANG),
	2864: uint16(273),
	2865: uint16(1),
	2866: uint16(anon_sym_LBRACK),
	2867: uint16(277),
	2868: uint16(1),
	2869: uint16(anon_sym_DQUOTE),
	2870: uint16(279),
	2871: uint16(1),
	2872: uint16(sym_integer),
	2873: uint16(305),
	2874: uint16(1),
	2875: uint16(anon_sym_RPAREN),
	2876: uint16(152),
	2877: uint16(1),
	2878: uint16(sym_expression),
	2879: uint16(281),
	2880: uint16(2),
	2881: uint16(anon_sym_true),
	2882: uint16(anon_sym_false),
	2883: uint16(160),
	2884: uint16(3),
	2885: uint16(sym_primary_expression),
	2886: uint16(sym_unary_expression),
	2887: uint16(sym_binary_expression),
	2888: uint16(163),
	2889: uint16(8),
	2890: uint16(sym_block),
	2891: uint16(sym_call_expression),
	2892: uint16(sym_array_access),
	2893: uint16(sym_scope_access),
	2894: uint16(sym_parenthesized_expression),
	2895: uint16(sym_list),
	2896: uint16(sym_string),
	2897: uint16(sym_boolean),
	2898: uint16(13),
	2899: uint16(3),
	2900: uint16(1),
	2901: uint16(sym_comment),
	2902: uint16(265),
	2903: uint16(1),
	2904: uint16(sym_identifier),
	2905: uint16(267),
	2906: uint16(1),
	2907: uint16(anon_sym_LPAREN),
	2908: uint16(269),
	2909: uint16(1),
	2910: uint16(anon_sym_LBRACE),
	2911: uint16(271),
	2912: uint16(1),
	2913: uint16(anon_sym_BANG),
	2914: uint16(273),
	2915: uint16(1),
	2916: uint16(anon_sym_LBRACK),
	2917: uint16(277),
	2918: uint16(1),
	2919: uint16(anon_sym_DQUOTE),
	2920: uint16(279),
	2921: uint16(1),
	2922: uint16(sym_integer),
	2923: uint16(307),
	2924: uint16(1),
	2925: uint16(anon_sym_RBRACK),
	2926: uint16(152),
	2927: uint16(1),
	2928: uint16(sym_expression),
	2929: uint16(281),
	2930: uint16(2),
	2931: uint16(anon_sym_true),
	2932: uint16(anon_sym_false),
	2933: uint16(160),
	2934: uint16(3),
	2935: uint16(sym_primary_expression),
	2936: uint16(sym_unary_expression),
	2937: uint16(sym_binary_expression),
	2938: uint16(163),
	2939: uint16(8),
	2940: uint16(sym_block),
	2941: uint16(sym_call_expression),
	2942: uint16(sym_array_access),
	2943: uint16(sym_scope_access),
	2944: uint16(sym_parenthesized_expression),
	2945: uint16(sym_list),
	2946: uint16(sym_string),
	2947: uint16(sym_boolean),
	2948: uint16(13),
	2949: uint16(3),
	2950: uint16(1),
	2951: uint16(sym_comment),
	2952: uint16(265),
	2953: uint16(1),
	2954: uint16(sym_identifier),
	2955: uint16(267),
	2956: uint16(1),
	2957: uint16(anon_sym_LPAREN),
	2958: uint16(269),
	2959: uint16(1),
	2960: uint16(anon_sym_LBRACE),
	2961: uint16(271),
	2962: uint16(1),
	2963: uint16(anon_sym_BANG),
	2964: uint16(273),
	2965: uint16(1),
	2966: uint16(anon_sym_LBRACK),
	2967: uint16(277),
	2968: uint16(1),
	2969: uint16(anon_sym_DQUOTE),
	2970: uint16(279),
	2971: uint16(1),
	2972: uint16(sym_integer),
	2973: uint16(309),
	2974: uint16(1),
	2975: uint16(anon_sym_RBRACK),
	2976: uint16(153),
	2977: uint16(1),
	2978: uint16(sym_expression),
	2979: uint16(281),
	2980: uint16(2),
	2981: uint16(anon_sym_true),
	2982: uint16(anon_sym_false),
	2983: uint16(160),
	2984: uint16(3),
	2985: uint16(sym_primary_expression),
	2986: uint16(sym_unary_expression),
	2987: uint16(sym_binary_expression),
	2988: uint16(163),
	2989: uint16(8),
	2990: uint16(sym_block),
	2991: uint16(sym_call_expression),
	2992: uint16(sym_array_access),
	2993: uint16(sym_scope_access),
	2994: uint16(sym_parenthesized_expression),
	2995: uint16(sym_list),
	2996: uint16(sym_string),
	2997: uint16(sym_boolean),
	2998: uint16(13),
	2999: uint16(3),
	3000: uint16(1),
	3001: uint16(sym_comment),
	3002: uint16(265),
	3003: uint16(1),
	3004: uint16(sym_identifier),
	3005: uint16(267),
	3006: uint16(1),
	3007: uint16(anon_sym_LPAREN),
	3008: uint16(269),
	3009: uint16(1),
	3010: uint16(anon_sym_LBRACE),
	3011: uint16(271),
	3012: uint16(1),
	3013: uint16(anon_sym_BANG),
	3014: uint16(273),
	3015: uint16(1),
	3016: uint16(anon_sym_LBRACK),
	3017: uint16(277),
	3018: uint16(1),
	3019: uint16(anon_sym_DQUOTE),
	3020: uint16(279),
	3021: uint16(1),
	3022: uint16(sym_integer),
	3023: uint16(311),
	3024: uint16(1),
	3025: uint16(anon_sym_RBRACK),
	3026: uint16(161),
	3027: uint16(1),
	3028: uint16(sym_expression),
	3029: uint16(281),
	3030: uint16(2),
	3031: uint16(anon_sym_true),
	3032: uint16(anon_sym_false),
	3033: uint16(160),
	3034: uint16(3),
	3035: uint16(sym_primary_expression),
	3036: uint16(sym_unary_expression),
	3037: uint16(sym_binary_expression),
	3038: uint16(163),
	3039: uint16(8),
	3040: uint16(sym_block),
	3041: uint16(sym_call_expression),
	3042: uint16(sym_array_access),
	3043: uint16(sym_scope_access),
	3044: uint16(sym_parenthesized_expression),
	3045: uint16(sym_list),
	3046: uint16(sym_string),
	3047: uint16(sym_boolean),
	3048: uint16(13),
	3049: uint16(3),
	3050: uint16(1),
	3051: uint16(sym_comment),
	3052: uint16(265),
	3053: uint16(1),
	3054: uint16(sym_identifier),
	3055: uint16(267),
	3056: uint16(1),
	3057: uint16(anon_sym_LPAREN),
	3058: uint16(269),
	3059: uint16(1),
	3060: uint16(anon_sym_LBRACE),
	3061: uint16(271),
	3062: uint16(1),
	3063: uint16(anon_sym_BANG),
	3064: uint16(273),
	3065: uint16(1),
	3066: uint16(anon_sym_LBRACK),
	3067: uint16(277),
	3068: uint16(1),
	3069: uint16(anon_sym_DQUOTE),
	3070: uint16(279),
	3071: uint16(1),
	3072: uint16(sym_integer),
	3073: uint16(313),
	3074: uint16(1),
	3075: uint16(anon_sym_RPAREN),
	3076: uint16(164),
	3077: uint16(1),
	3078: uint16(sym_expression),
	3079: uint16(281),
	3080: uint16(2),
	3081: uint16(anon_sym_true),
	3082: uint16(anon_sym_false),
	3083: uint16(160),
	3084: uint16(3),
	3085: uint16(sym_primary_expression),
	3086: uint16(sym_unary_expression),
	3087: uint16(sym_binary_expression),
	3088: uint16(163),
	3089: uint16(8),
	3090: uint16(sym_block),
	3091: uint16(sym_call_expression),
	3092: uint16(sym_array_access),
	3093: uint16(sym_scope_access),
	3094: uint16(sym_parenthesized_expression),
	3095: uint16(sym_list),
	3096: uint16(sym_string),
	3097: uint16(sym_boolean),
	3098: uint16(13),
	3099: uint16(3),
	3100: uint16(1),
	3101: uint16(sym_comment),
	3102: uint16(265),
	3103: uint16(1),
	3104: uint16(sym_identifier),
	3105: uint16(267),
	3106: uint16(1),
	3107: uint16(anon_sym_LPAREN),
	3108: uint16(269),
	3109: uint16(1),
	3110: uint16(anon_sym_LBRACE),
	3111: uint16(271),
	3112: uint16(1),
	3113: uint16(anon_sym_BANG),
	3114: uint16(273),
	3115: uint16(1),
	3116: uint16(anon_sym_LBRACK),
	3117: uint16(277),
	3118: uint16(1),
	3119: uint16(anon_sym_DQUOTE),
	3120: uint16(279),
	3121: uint16(1),
	3122: uint16(sym_integer),
	3123: uint16(315),
	3124: uint16(1),
	3125: uint16(anon_sym_RPAREN),
	3126: uint16(152),
	3127: uint16(1),
	3128: uint16(sym_expression),
	3129: uint16(281),
	3130: uint16(2),
	3131: uint16(anon_sym_true),
	3132: uint16(anon_sym_false),
	3133: uint16(160),
	3134: uint16(3),
	3135: uint16(sym_primary_expression),
	3136: uint16(sym_unary_expression),
	3137: uint16(sym_binary_expression),
	3138: uint16(163),
	3139: uint16(8),
	3140: uint16(sym_block),
	3141: uint16(sym_call_expression),
	3142: uint16(sym_array_access),
	3143: uint16(sym_scope_access),
	3144: uint16(sym_parenthesized_expression),
	3145: uint16(sym_list),
	3146: uint16(sym_string),
	3147: uint16(sym_boolean),
	3148: uint16(12),
	3149: uint16(3),
	3150: uint16(1),
	3151: uint16(sym_comment),
	3152: uint16(11),
	3153: uint16(1),
	3154: uint16(anon_sym_LPAREN),
	3155: uint16(17),
	3156: uint16(1),
	3157: uint16(anon_sym_LBRACE),
	3158: uint16(19),
	3159: uint16(1),
	3160: uint16(anon_sym_BANG),
	3161: uint16(21),
	3162: uint16(1),
	3163: uint16(anon_sym_LBRACK),
	3164: uint16(23),
	3165: uint16(1),
	3166: uint16(anon_sym_DQUOTE),
	3167: uint16(25),
	3168: uint16(1),
	3169: uint16(sym_integer),
	3170: uint16(317),
	3171: uint16(1),
	3172: uint16(sym_identifier),
	3173: uint16(63),
	3174: uint16(1),
	3175: uint16(sym_expression),
	3176: uint16(27),
	3177: uint16(2),
	3178: uint16(anon_sym_true),
	3179: uint16(anon_sym_false),
	3180: uint16(72),
	3181: uint16(3),
	3182: uint16(sym_primary_expression),
	3183: uint16(sym_unary_expression),
	3184: uint16(sym_binary_expression),
	3185: uint16(53),
	3186: uint16(8),
	3187: uint16(sym_block),
	3188: uint16(sym_call_expression),
	3189: uint16(sym_array_access),
	3190: uint16(sym_scope_access),
	3191: uint16(sym_parenthesized_expression),
	3192: uint16(sym_list),
	3193: uint16(sym_string),
	3194: uint16(sym_boolean),
	3195: uint16(12),
	3196: uint16(3),
	3197: uint16(1),
	3198: uint16(sym_comment),
	3199: uint16(11),
	3200: uint16(1),
	3201: uint16(anon_sym_LPAREN),
	3202: uint16(17),
	3203: uint16(1),
	3204: uint16(anon_sym_LBRACE),
	3205: uint16(19),
	3206: uint16(1),
	3207: uint16(anon_sym_BANG),
	3208: uint16(21),
	3209: uint16(1),
	3210: uint16(anon_sym_LBRACK),
	3211: uint16(23),
	3212: uint16(1),
	3213: uint16(anon_sym_DQUOTE),
	3214: uint16(25),
	3215: uint16(1),
	3216: uint16(sym_integer),
	3217: uint16(317),
	3218: uint16(1),
	3219: uint16(sym_identifier),
	3220: uint16(62),
	3221: uint16(1),
	3222: uint16(sym_expression),
	3223: uint16(27),
	3224: uint16(2),
	3225: uint16(anon_sym_true),
	3226: uint16(anon_sym_false),
	3227: uint16(72),
	3228: uint16(3),
	3229: uint16(sym_primary_expression),
	3230: uint16(sym_unary_expression),
	3231: uint16(sym_binary_expression),
	3232: uint16(53),
	3233: uint16(8),
	3234: uint16(sym_block),
	3235: uint16(sym_call_expression),
	3236: uint16(sym_array_access),
	3237: uint16(sym_scope_access),
	3238: uint16(sym_parenthesized_expression),
	3239: uint16(sym_list),
	3240: uint16(sym_string),
	3241: uint16(sym_boolean),
	3242: uint16(12),
	3243: uint16(3),
	3244: uint16(1),
	3245: uint16(sym_comment),
	3246: uint16(265),
	3247: uint16(1),
	3248: uint16(sym_identifier),
	3249: uint16(267),
	3250: uint16(1),
	3251: uint16(anon_sym_LPAREN),
	3252: uint16(269),
	3253: uint16(1),
	3254: uint16(anon_sym_LBRACE),
	3255: uint16(271),
	3256: uint16(1),
	3257: uint16(anon_sym_BANG),
	3258: uint16(273),
	3259: uint16(1),
	3260: uint16(anon_sym_LBRACK),
	3261: uint16(277),
	3262: uint16(1),
	3263: uint16(anon_sym_DQUOTE),
	3264: uint16(279),
	3265: uint16(1),
	3266: uint16(sym_integer),
	3267: uint16(173),
	3268: uint16(1),
	3269: uint16(sym_expression),
	3270: uint16(281),
	3271: uint16(2),
	3272: uint16(anon_sym_true),
	3273: uint16(anon_sym_false),
	3274: uint16(160),
	3275: uint16(3),
	3276: uint16(sym_primary_expression),
	3277: uint16(sym_unary_expression),
	3278: uint16(sym_binary_expression),
	3279: uint16(163),
	3280: uint16(8),
	3281: uint16(sym_block),
	3282: uint16(sym_call_expression),
	3283: uint16(sym_array_access),
	3284: uint16(sym_scope_access),
	3285: uint16(sym_parenthesized_expression),
	3286: uint16(sym_list),
	3287: uint16(sym_string),
	3288: uint16(sym_boolean),
	3289: uint16(12),
	3290: uint16(3),
	3291: uint16(1),
	3292: uint16(sym_comment),
	3293: uint16(265),
	3294: uint16(1),
	3295: uint16(sym_identifier),
	3296: uint16(267),
	3297: uint16(1),
	3298: uint16(anon_sym_LPAREN),
	3299: uint16(269),
	3300: uint16(1),
	3301: uint16(anon_sym_LBRACE),
	3302: uint16(271),
	3303: uint16(1),
	3304: uint16(anon_sym_BANG),
	3305: uint16(273),
	3306: uint16(1),
	3307: uint16(anon_sym_LBRACK),
	3308: uint16(277),
	3309: uint16(1),
	3310: uint16(anon_sym_DQUOTE),
	3311: uint16(279),
	3312: uint16(1),
	3313: uint16(sym_integer),
	3314: uint16(182),
	3315: uint16(1),
	3316: uint16(sym_expression),
	3317: uint16(281),
	3318: uint16(2),
	3319: uint16(anon_sym_true),
	3320: uint16(anon_sym_false),
	3321: uint16(160),
	3322: uint16(3),
	3323: uint16(sym_primary_expression),
	3324: uint16(sym_unary_expression),
	3325: uint16(sym_binary_expression),
	3326: uint16(163),
	3327: uint16(8),
	3328: uint16(sym_block),
	3329: uint16(sym_call_expression),
	3330: uint16(sym_array_access),
	3331: uint16(sym_scope_access),
	3332: uint16(sym_parenthesized_expression),
	3333: uint16(sym_list),
	3334: uint16(sym_string),
	3335: uint16(sym_boolean),
	3336: uint16(12),
	3337: uint16(3),
	3338: uint16(1),
	3339: uint16(sym_comment),
	3340: uint16(265),
	3341: uint16(1),
	3342: uint16(sym_identifier),
	3343: uint16(267),
	3344: uint16(1),
	3345: uint16(anon_sym_LPAREN),
	3346: uint16(269),
	3347: uint16(1),
	3348: uint16(anon_sym_LBRACE),
	3349: uint16(271),
	3350: uint16(1),
	3351: uint16(anon_sym_BANG),
	3352: uint16(273),
	3353: uint16(1),
	3354: uint16(anon_sym_LBRACK),
	3355: uint16(277),
	3356: uint16(1),
	3357: uint16(anon_sym_DQUOTE),
	3358: uint16(279),
	3359: uint16(1),
	3360: uint16(sym_integer),
	3361: uint16(186),
	3362: uint16(1),
	3363: uint16(sym_expression),
	3364: uint16(281),
	3365: uint16(2),
	3366: uint16(anon_sym_true),
	3367: uint16(anon_sym_false),
	3368: uint16(160),
	3369: uint16(3),
	3370: uint16(sym_primary_expression),
	3371: uint16(sym_unary_expression),
	3372: uint16(sym_binary_expression),
	3373: uint16(163),
	3374: uint16(8),
	3375: uint16(sym_block),
	3376: uint16(sym_call_expression),
	3377: uint16(sym_array_access),
	3378: uint16(sym_scope_access),
	3379: uint16(sym_parenthesized_expression),
	3380: uint16(sym_list),
	3381: uint16(sym_string),
	3382: uint16(sym_boolean),
	3383: uint16(12),
	3384: uint16(3),
	3385: uint16(1),
	3386: uint16(sym_comment),
	3387: uint16(35),
	3388: uint16(1),
	3389: uint16(anon_sym_LPAREN),
	3390: uint16(41),
	3391: uint16(1),
	3392: uint16(anon_sym_LBRACE),
	3393: uint16(45),
	3394: uint16(1),
	3395: uint16(anon_sym_BANG),
	3396: uint16(47),
	3397: uint16(1),
	3398: uint16(anon_sym_LBRACK),
	3399: uint16(49),
	3400: uint16(1),
	3401: uint16(anon_sym_DQUOTE),
	3402: uint16(51),
	3403: uint16(1),
	3404: uint16(sym_integer),
	3405: uint16(319),
	3406: uint16(1),
	3407: uint16(sym_identifier),
	3408: uint16(51),
	3409: uint16(1),
	3410: uint16(sym_expression),
	3411: uint16(53),
	3412: uint16(2),
	3413: uint16(anon_sym_true),
	3414: uint16(anon_sym_false),
	3415: uint16(41),
	3416: uint16(3),
	3417: uint16(sym_primary_expression),
	3418: uint16(sym_unary_expression),
	3419: uint16(sym_binary_expression),
	3420: uint16(43),
	3421: uint16(8),
	3422: uint16(sym_block),
	3423: uint16(sym_call_expression),
	3424: uint16(sym_array_access),
	3425: uint16(sym_scope_access),
	3426: uint16(sym_parenthesized_expression),
	3427: uint16(sym_list),
	3428: uint16(sym_string),
	3429: uint16(sym_boolean),
	3430: uint16(12),
	3431: uint16(3),
	3432: uint16(1),
	3433: uint16(sym_comment),
	3434: uint16(265),
	3435: uint16(1),
	3436: uint16(sym_identifier),
	3437: uint16(267),
	3438: uint16(1),
	3439: uint16(anon_sym_LPAREN),
	3440: uint16(269),
	3441: uint16(1),
	3442: uint16(anon_sym_LBRACE),
	3443: uint16(271),
	3444: uint16(1),
	3445: uint16(anon_sym_BANG),
	3446: uint16(273),
	3447: uint16(1),
	3448: uint16(anon_sym_LBRACK),
	3449: uint16(277),
	3450: uint16(1),
	3451: uint16(anon_sym_DQUOTE),
	3452: uint16(279),
	3453: uint16(1),
	3454: uint16(sym_integer),
	3455: uint16(176),
	3456: uint16(1),
	3457: uint16(sym_expression),
	3458: uint16(281),
	3459: uint16(2),
	3460: uint16(anon_sym_true),
	3461: uint16(anon_sym_false),
	3462: uint16(160),
	3463: uint16(3),
	3464: uint16(sym_primary_expression),
	3465: uint16(sym_unary_expression),
	3466: uint16(sym_binary_expression),
	3467: uint16(163),
	3468: uint16(8),
	3469: uint16(sym_block),
	3470: uint16(sym_call_expression),
	3471: uint16(sym_array_access),
	3472: uint16(sym_scope_access),
	3473: uint16(sym_parenthesized_expression),
	3474: uint16(sym_list),
	3475: uint16(sym_string),
	3476: uint16(sym_boolean),
	3477: uint16(12),
	3478: uint16(3),
	3479: uint16(1),
	3480: uint16(sym_comment),
	3481: uint16(265),
	3482: uint16(1),
	3483: uint16(sym_identifier),
	3484: uint16(267),
	3485: uint16(1),
	3486: uint16(anon_sym_LPAREN),
	3487: uint16(269),
	3488: uint16(1),
	3489: uint16(anon_sym_LBRACE),
	3490: uint16(271),
	3491: uint16(1),
	3492: uint16(anon_sym_BANG),
	3493: uint16(273),
	3494: uint16(1),
	3495: uint16(anon_sym_LBRACK),
	3496: uint16(277),
	3497: uint16(1),
	3498: uint16(anon_sym_DQUOTE),
	3499: uint16(279),
	3500: uint16(1),
	3501: uint16(sym_integer),
	3502: uint16(169),
	3503: uint16(1),
	3504: uint16(sym_expression),
	3505: uint16(281),
	3506: uint16(2),
	3507: uint16(anon_sym_true),
	3508: uint16(anon_sym_false),
	3509: uint16(160),
	3510: uint16(3),
	3511: uint16(sym_primary_expression),
	3512: uint16(sym_unary_expression),
	3513: uint16(sym_binary_expression),
	3514: uint16(163),
	3515: uint16(8),
	3516: uint16(sym_block),
	3517: uint16(sym_call_expression),
	3518: uint16(sym_array_access),
	3519: uint16(sym_scope_access),
	3520: uint16(sym_parenthesized_expression),
	3521: uint16(sym_list),
	3522: uint16(sym_string),
	3523: uint16(sym_boolean),
	3524: uint16(13),
	3525: uint16(3),
	3526: uint16(1),
	3527: uint16(sym_comment),
	3528: uint16(35),
	3529: uint16(1),
	3530: uint16(anon_sym_LPAREN),
	3531: uint16(41),
	3532: uint16(1),
	3533: uint16(anon_sym_LBRACE),
	3534: uint16(47),
	3535: uint16(1),
	3536: uint16(anon_sym_LBRACK),
	3537: uint16(49),
	3538: uint16(1),
	3539: uint16(anon_sym_DQUOTE),
	3540: uint16(51),
	3541: uint16(1),
	3542: uint16(sym_integer),
	3543: uint16(271),
	3544: uint16(1),
	3545: uint16(anon_sym_BANG),
	3546: uint16(319),
	3547: uint16(1),
	3548: uint16(sym_identifier),
	3549: uint16(38),
	3550: uint16(1),
	3551: uint16(sym_primary_expression),
	3552: uint16(188),
	3553: uint16(1),
	3554: uint16(sym_expression),
	3555: uint16(53),
	3556: uint16(2),
	3557: uint16(anon_sym_true),
	3558: uint16(anon_sym_false),
	3559: uint16(160),
	3560: uint16(2),
	3561: uint16(sym_unary_expression),
	3562: uint16(sym_binary_expression),
	3563: uint16(43),
	3564: uint16(8),
	3565: uint16(sym_block),
	3566: uint16(sym_call_expression),
	3567: uint16(sym_array_access),
	3568: uint16(sym_scope_access),
	3569: uint16(sym_parenthesized_expression),
	3570: uint16(sym_list),
	3571: uint16(sym_string),
	3572: uint16(sym_boolean),
	3573: uint16(12),
	3574: uint16(3),
	3575: uint16(1),
	3576: uint16(sym_comment),
	3577: uint16(265),
	3578: uint16(1),
	3579: uint16(sym_identifier),
	3580: uint16(267),
	3581: uint16(1),
	3582: uint16(anon_sym_LPAREN),
	3583: uint16(269),
	3584: uint16(1),
	3585: uint16(anon_sym_LBRACE),
	3586: uint16(271),
	3587: uint16(1),
	3588: uint16(anon_sym_BANG),
	3589: uint16(273),
	3590: uint16(1),
	3591: uint16(anon_sym_LBRACK),
	3592: uint16(277),
	3593: uint16(1),
	3594: uint16(anon_sym_DQUOTE),
	3595: uint16(279),
	3596: uint16(1),
	3597: uint16(sym_integer),
	3598: uint16(177),
	3599: uint16(1),
	3600: uint16(sym_expression),
	3601: uint16(281),
	3602: uint16(2),
	3603: uint16(anon_sym_true),
	3604: uint16(anon_sym_false),
	3605: uint16(160),
	3606: uint16(3),
	3607: uint16(sym_primary_expression),
	3608: uint16(sym_unary_expression),
	3609: uint16(sym_binary_expression),
	3610: uint16(163),
	3611: uint16(8),
	3612: uint16(sym_block),
	3613: uint16(sym_call_expression),
	3614: uint16(sym_array_access),
	3615: uint16(sym_scope_access),
	3616: uint16(sym_parenthesized_expression),
	3617: uint16(sym_list),
	3618: uint16(sym_string),
	3619: uint16(sym_boolean),
	3620: uint16(12),
	3621: uint16(3),
	3622: uint16(1),
	3623: uint16(sym_comment),
	3624: uint16(11),
	3625: uint16(1),
	3626: uint16(anon_sym_LPAREN),
	3627: uint16(17),
	3628: uint16(1),
	3629: uint16(anon_sym_LBRACE),
	3630: uint16(19),
	3631: uint16(1),
	3632: uint16(anon_sym_BANG),
	3633: uint16(21),
	3634: uint16(1),
	3635: uint16(anon_sym_LBRACK),
	3636: uint16(23),
	3637: uint16(1),
	3638: uint16(anon_sym_DQUOTE),
	3639: uint16(25),
	3640: uint16(1),
	3641: uint16(sym_integer),
	3642: uint16(317),
	3643: uint16(1),
	3644: uint16(sym_identifier),
	3645: uint16(65),
	3646: uint16(1),
	3647: uint16(sym_expression),
	3648: uint16(27),
	3649: uint16(2),
	3650: uint16(anon_sym_true),
	3651: uint16(anon_sym_false),
	3652: uint16(72),
	3653: uint16(3),
	3654: uint16(sym_primary_expression),
	3655: uint16(sym_unary_expression),
	3656: uint16(sym_binary_expression),
	3657: uint16(53),
	3658: uint16(8),
	3659: uint16(sym_block),
	3660: uint16(sym_call_expression),
	3661: uint16(sym_array_access),
	3662: uint16(sym_scope_access),
	3663: uint16(sym_parenthesized_expression),
	3664: uint16(sym_list),
	3665: uint16(sym_string),
	3666: uint16(sym_boolean),
	3667: uint16(12),
	3668: uint16(3),
	3669: uint16(1),
	3670: uint16(sym_comment),
	3671: uint16(11),
	3672: uint16(1),
	3673: uint16(anon_sym_LPAREN),
	3674: uint16(17),
	3675: uint16(1),
	3676: uint16(anon_sym_LBRACE),
	3677: uint16(19),
	3678: uint16(1),
	3679: uint16(anon_sym_BANG),
	3680: uint16(21),
	3681: uint16(1),
	3682: uint16(anon_sym_LBRACK),
	3683: uint16(23),
	3684: uint16(1),
	3685: uint16(anon_sym_DQUOTE),
	3686: uint16(25),
	3687: uint16(1),
	3688: uint16(sym_integer),
	3689: uint16(317),
	3690: uint16(1),
	3691: uint16(sym_identifier),
	3692: uint16(64),
	3693: uint16(1),
	3694: uint16(sym_expression),
	3695: uint16(27),
	3696: uint16(2),
	3697: uint16(anon_sym_true),
	3698: uint16(anon_sym_false),
	3699: uint16(72),
	3700: uint16(3),
	3701: uint16(sym_primary_expression),
	3702: uint16(sym_unary_expression),
	3703: uint16(sym_binary_expression),
	3704: uint16(53),
	3705: uint16(8),
	3706: uint16(sym_block),
	3707: uint16(sym_call_expression),
	3708: uint16(sym_array_access),
	3709: uint16(sym_scope_access),
	3710: uint16(sym_parenthesized_expression),
	3711: uint16(sym_list),
	3712: uint16(sym_string),
	3713: uint16(sym_boolean),
	3714: uint16(13),
	3715: uint16(3),
	3716: uint16(1),
	3717: uint16(sym_comment),
	3718: uint16(11),
	3719: uint16(1),
	3720: uint16(anon_sym_LPAREN),
	3721: uint16(17),
	3722: uint16(1),
	3723: uint16(anon_sym_LBRACE),
	3724: uint16(21),
	3725: uint16(1),
	3726: uint16(anon_sym_LBRACK),
	3727: uint16(23),
	3728: uint16(1),
	3729: uint16(anon_sym_DQUOTE),
	3730: uint16(25),
	3731: uint16(1),
	3732: uint16(sym_integer),
	3733: uint16(271),
	3734: uint16(1),
	3735: uint16(anon_sym_BANG),
	3736: uint16(317),
	3737: uint16(1),
	3738: uint16(sym_identifier),
	3739: uint16(36),
	3740: uint16(1),
	3741: uint16(sym_primary_expression),
	3742: uint16(187),
	3743: uint16(1),
	3744: uint16(sym_expression),
	3745: uint16(27),
	3746: uint16(2),
	3747: uint16(anon_sym_true),
	3748: uint16(anon_sym_false),
	3749: uint16(160),
	3750: uint16(2),
	3751: uint16(sym_unary_expression),
	3752: uint16(sym_binary_expression),
	3753: uint16(53),
	3754: uint16(8),
	3755: uint16(sym_block),
	3756: uint16(sym_call_expression),
	3757: uint16(sym_array_access),
	3758: uint16(sym_scope_access),
	3759: uint16(sym_parenthesized_expression),
	3760: uint16(sym_list),
	3761: uint16(sym_string),
	3762: uint16(sym_boolean),
	3763: uint16(12),
	3764: uint16(3),
	3765: uint16(1),
	3766: uint16(sym_comment),
	3767: uint16(265),
	3768: uint16(1),
	3769: uint16(sym_identifier),
	3770: uint16(267),
	3771: uint16(1),
	3772: uint16(anon_sym_LPAREN),
	3773: uint16(269),
	3774: uint16(1),
	3775: uint16(anon_sym_LBRACE),
	3776: uint16(271),
	3777: uint16(1),
	3778: uint16(anon_sym_BANG),
	3779: uint16(273),
	3780: uint16(1),
	3781: uint16(anon_sym_LBRACK),
	3782: uint16(277),
	3783: uint16(1),
	3784: uint16(anon_sym_DQUOTE),
	3785: uint16(279),
	3786: uint16(1),
	3787: uint16(sym_integer),
	3788: uint16(181),
	3789: uint16(1),
	3790: uint16(sym_expression),
	3791: uint16(281),
	3792: uint16(2),
	3793: uint16(anon_sym_true),
	3794: uint16(anon_sym_false),
	3795: uint16(160),
	3796: uint16(3),
	3797: uint16(sym_primary_expression),
	3798: uint16(sym_unary_expression),
	3799: uint16(sym_binary_expression),
	3800: uint16(163),
	3801: uint16(8),
	3802: uint16(sym_block),
	3803: uint16(sym_call_expression),
	3804: uint16(sym_array_access),
	3805: uint16(sym_scope_access),
	3806: uint16(sym_parenthesized_expression),
	3807: uint16(sym_list),
	3808: uint16(sym_string),
	3809: uint16(sym_boolean),
	3810: uint16(12),
	3811: uint16(3),
	3812: uint16(1),
	3813: uint16(sym_comment),
	3814: uint16(35),
	3815: uint16(1),
	3816: uint16(anon_sym_LPAREN),
	3817: uint16(41),
	3818: uint16(1),
	3819: uint16(anon_sym_LBRACE),
	3820: uint16(45),
	3821: uint16(1),
	3822: uint16(anon_sym_BANG),
	3823: uint16(47),
	3824: uint16(1),
	3825: uint16(anon_sym_LBRACK),
	3826: uint16(49),
	3827: uint16(1),
	3828: uint16(anon_sym_DQUOTE),
	3829: uint16(51),
	3830: uint16(1),
	3831: uint16(sym_integer),
	3832: uint16(319),
	3833: uint16(1),
	3834: uint16(sym_identifier),
	3835: uint16(44),
	3836: uint16(1),
	3837: uint16(sym_expression),
	3838: uint16(53),
	3839: uint16(2),
	3840: uint16(anon_sym_true),
	3841: uint16(anon_sym_false),
	3842: uint16(41),
	3843: uint16(3),
	3844: uint16(sym_primary_expression),
	3845: uint16(sym_unary_expression),
	3846: uint16(sym_binary_expression),
	3847: uint16(43),
	3848: uint16(8),
	3849: uint16(sym_block),
	3850: uint16(sym_call_expression),
	3851: uint16(sym_array_access),
	3852: uint16(sym_scope_access),
	3853: uint16(sym_parenthesized_expression),
	3854: uint16(sym_list),
	3855: uint16(sym_string),
	3856: uint16(sym_boolean),
	3857: uint16(12),
	3858: uint16(3),
	3859: uint16(1),
	3860: uint16(sym_comment),
	3861: uint16(265),
	3862: uint16(1),
	3863: uint16(sym_identifier),
	3864: uint16(267),
	3865: uint16(1),
	3866: uint16(anon_sym_LPAREN),
	3867: uint16(269),
	3868: uint16(1),
	3869: uint16(anon_sym_LBRACE),
	3870: uint16(271),
	3871: uint16(1),
	3872: uint16(anon_sym_BANG),
	3873: uint16(273),
	3874: uint16(1),
	3875: uint16(anon_sym_LBRACK),
	3876: uint16(277),
	3877: uint16(1),
	3878: uint16(anon_sym_DQUOTE),
	3879: uint16(279),
	3880: uint16(1),
	3881: uint16(sym_integer),
	3882: uint16(149),
	3883: uint16(1),
	3884: uint16(sym_expression),
	3885: uint16(281),
	3886: uint16(2),
	3887: uint16(anon_sym_true),
	3888: uint16(anon_sym_false),
	3889: uint16(160),
	3890: uint16(3),
	3891: uint16(sym_primary_expression),
	3892: uint16(sym_unary_expression),
	3893: uint16(sym_binary_expression),
	3894: uint16(163),
	3895: uint16(8),
	3896: uint16(sym_block),
	3897: uint16(sym_call_expression),
	3898: uint16(sym_array_access),
	3899: uint16(sym_scope_access),
	3900: uint16(sym_parenthesized_expression),
	3901: uint16(sym_list),
	3902: uint16(sym_string),
	3903: uint16(sym_boolean),
	3904: uint16(12),
	3905: uint16(3),
	3906: uint16(1),
	3907: uint16(sym_comment),
	3908: uint16(265),
	3909: uint16(1),
	3910: uint16(sym_identifier),
	3911: uint16(267),
	3912: uint16(1),
	3913: uint16(anon_sym_LPAREN),
	3914: uint16(269),
	3915: uint16(1),
	3916: uint16(anon_sym_LBRACE),
	3917: uint16(271),
	3918: uint16(1),
	3919: uint16(anon_sym_BANG),
	3920: uint16(273),
	3921: uint16(1),
	3922: uint16(anon_sym_LBRACK),
	3923: uint16(277),
	3924: uint16(1),
	3925: uint16(anon_sym_DQUOTE),
	3926: uint16(279),
	3927: uint16(1),
	3928: uint16(sym_integer),
	3929: uint16(150),
	3930: uint16(1),
	3931: uint16(sym_expression),
	3932: uint16(281),
	3933: uint16(2),
	3934: uint16(anon_sym_true),
	3935: uint16(anon_sym_false),
	3936: uint16(160),
	3937: uint16(3),
	3938: uint16(sym_primary_expression),
	3939: uint16(sym_unary_expression),
	3940: uint16(sym_binary_expression),
	3941: uint16(163),
	3942: uint16(8),
	3943: uint16(sym_block),
	3944: uint16(sym_call_expression),
	3945: uint16(sym_array_access),
	3946: uint16(sym_scope_access),
	3947: uint16(sym_parenthesized_expression),
	3948: uint16(sym_list),
	3949: uint16(sym_string),
	3950: uint16(sym_boolean),
	3951: uint16(12),
	3952: uint16(3),
	3953: uint16(1),
	3954: uint16(sym_comment),
	3955: uint16(265),
	3956: uint16(1),
	3957: uint16(sym_identifier),
	3958: uint16(267),
	3959: uint16(1),
	3960: uint16(anon_sym_LPAREN),
	3961: uint16(269),
	3962: uint16(1),
	3963: uint16(anon_sym_LBRACE),
	3964: uint16(271),
	3965: uint16(1),
	3966: uint16(anon_sym_BANG),
	3967: uint16(273),
	3968: uint16(1),
	3969: uint16(anon_sym_LBRACK),
	3970: uint16(277),
	3971: uint16(1),
	3972: uint16(anon_sym_DQUOTE),
	3973: uint16(279),
	3974: uint16(1),
	3975: uint16(sym_integer),
	3976: uint16(138),
	3977: uint16(1),
	3978: uint16(sym_expression),
	3979: uint16(281),
	3980: uint16(2),
	3981: uint16(anon_sym_true),
	3982: uint16(anon_sym_false),
	3983: uint16(160),
	3984: uint16(3),
	3985: uint16(sym_primary_expression),
	3986: uint16(sym_unary_expression),
	3987: uint16(sym_binary_expression),
	3988: uint16(163),
	3989: uint16(8),
	3990: uint16(sym_block),
	3991: uint16(sym_call_expression),
	3992: uint16(sym_array_access),
	3993: uint16(sym_scope_access),
	3994: uint16(sym_parenthesized_expression),
	3995: uint16(sym_list),
	3996: uint16(sym_string),
	3997: uint16(sym_boolean),
	3998: uint16(12),
	3999: uint16(3),
	4000: uint16(1),
	4001: uint16(sym_comment),
	4002: uint16(265),
	4003: uint16(1),
	4004: uint16(sym_identifier),
	4005: uint16(267),
	4006: uint16(1),
	4007: uint16(anon_sym_LPAREN),
	4008: uint16(269),
	4009: uint16(1),
	4010: uint16(anon_sym_LBRACE),
	4011: uint16(271),
	4012: uint16(1),
	4013: uint16(anon_sym_BANG),
	4014: uint16(273),
	4015: uint16(1),
	4016: uint16(anon_sym_LBRACK),
	4017: uint16(277),
	4018: uint16(1),
	4019: uint16(anon_sym_DQUOTE),
	4020: uint16(279),
	4021: uint16(1),
	4022: uint16(sym_integer),
	4023: uint16(154),
	4024: uint16(1),
	4025: uint16(sym_expression),
	4026: uint16(281),
	4027: uint16(2),
	4028: uint16(anon_sym_true),
	4029: uint16(anon_sym_false),
	4030: uint16(160),
	4031: uint16(3),
	4032: uint16(sym_primary_expression),
	4033: uint16(sym_unary_expression),
	4034: uint16(sym_binary_expression),
	4035: uint16(163),
	4036: uint16(8),
	4037: uint16(sym_block),
	4038: uint16(sym_call_expression),
	4039: uint16(sym_array_access),
	4040: uint16(sym_scope_access),
	4041: uint16(sym_parenthesized_expression),
	4042: uint16(sym_list),
	4043: uint16(sym_string),
	4044: uint16(sym_boolean),
	4045: uint16(12),
	4046: uint16(3),
	4047: uint16(1),
	4048: uint16(sym_comment),
	4049: uint16(265),
	4050: uint16(1),
	4051: uint16(sym_identifier),
	4052: uint16(267),
	4053: uint16(1),
	4054: uint16(anon_sym_LPAREN),
	4055: uint16(269),
	4056: uint16(1),
	4057: uint16(anon_sym_LBRACE),
	4058: uint16(271),
	4059: uint16(1),
	4060: uint16(anon_sym_BANG),
	4061: uint16(273),
	4062: uint16(1),
	4063: uint16(anon_sym_LBRACK),
	4064: uint16(277),
	4065: uint16(1),
	4066: uint16(anon_sym_DQUOTE),
	4067: uint16(279),
	4068: uint16(1),
	4069: uint16(sym_integer),
	4070: uint16(175),
	4071: uint16(1),
	4072: uint16(sym_expression),
	4073: uint16(281),
	4074: uint16(2),
	4075: uint16(anon_sym_true),
	4076: uint16(anon_sym_false),
	4077: uint16(160),
	4078: uint16(3),
	4079: uint16(sym_primary_expression),
	4080: uint16(sym_unary_expression),
	4081: uint16(sym_binary_expression),
	4082: uint16(163),
	4083: uint16(8),
	4084: uint16(sym_block),
	4085: uint16(sym_call_expression),
	4086: uint16(sym_array_access),
	4087: uint16(sym_scope_access),
	4088: uint16(sym_parenthesized_expression),
	4089: uint16(sym_list),
	4090: uint16(sym_string),
	4091: uint16(sym_boolean),
	4092: uint16(12),
	4093: uint16(3),
	4094: uint16(1),
	4095: uint16(sym_comment),
	4096: uint16(35),
	4097: uint16(1),
	4098: uint16(anon_sym_LPAREN),
	4099: uint16(41),
	4100: uint16(1),
	4101: uint16(anon_sym_LBRACE),
	4102: uint16(45),
	4103: uint16(1),
	4104: uint16(anon_sym_BANG),
	4105: uint16(47),
	4106: uint16(1),
	4107: uint16(anon_sym_LBRACK),
	4108: uint16(49),
	4109: uint16(1),
	4110: uint16(anon_sym_DQUOTE),
	4111: uint16(51),
	4112: uint16(1),
	4113: uint16(sym_integer),
	4114: uint16(319),
	4115: uint16(1),
	4116: uint16(sym_identifier),
	4117: uint16(49),
	4118: uint16(1),
	4119: uint16(sym_expression),
	4120: uint16(53),
	4121: uint16(2),
	4122: uint16(anon_sym_true),
	4123: uint16(anon_sym_false),
	4124: uint16(41),
	4125: uint16(3),
	4126: uint16(sym_primary_expression),
	4127: uint16(sym_unary_expression),
	4128: uint16(sym_binary_expression),
	4129: uint16(43),
	4130: uint16(8),
	4131: uint16(sym_block),
	4132: uint16(sym_call_expression),
	4133: uint16(sym_array_access),
	4134: uint16(sym_scope_access),
	4135: uint16(sym_parenthesized_expression),
	4136: uint16(sym_list),
	4137: uint16(sym_string),
	4138: uint16(sym_boolean),
	4139: uint16(13),
	4140: uint16(3),
	4141: uint16(1),
	4142: uint16(sym_comment),
	4143: uint16(265),
	4144: uint16(1),
	4145: uint16(sym_identifier),
	4146: uint16(267),
	4147: uint16(1),
	4148: uint16(anon_sym_LPAREN),
	4149: uint16(269),
	4150: uint16(1),
	4151: uint16(anon_sym_LBRACE),
	4152: uint16(271),
	4153: uint16(1),
	4154: uint16(anon_sym_BANG),
	4155: uint16(273),
	4156: uint16(1),
	4157: uint16(anon_sym_LBRACK),
	4158: uint16(277),
	4159: uint16(1),
	4160: uint16(anon_sym_DQUOTE),
	4161: uint16(279),
	4162: uint16(1),
	4163: uint16(sym_integer),
	4164: uint16(158),
	4165: uint16(1),
	4166: uint16(sym_primary_expression),
	4167: uint16(189),
	4168: uint16(1),
	4169: uint16(sym_expression),
	4170: uint16(281),
	4171: uint16(2),
	4172: uint16(anon_sym_true),
	4173: uint16(anon_sym_false),
	4174: uint16(160),
	4175: uint16(2),
	4176: uint16(sym_unary_expression),
	4177: uint16(sym_binary_expression),
	4178: uint16(163),
	4179: uint16(8),
	4180: uint16(sym_block),
	4181: uint16(sym_call_expression),
	4182: uint16(sym_array_access),
	4183: uint16(sym_scope_access),
	4184: uint16(sym_parenthesized_expression),
	4185: uint16(sym_list),
	4186: uint16(sym_string),
	4187: uint16(sym_boolean),
	4188: uint16(12),
	4189: uint16(3),
	4190: uint16(1),
	4191: uint16(sym_comment),
	4192: uint16(35),
	4193: uint16(1),
	4194: uint16(anon_sym_LPAREN),
	4195: uint16(41),
	4196: uint16(1),
	4197: uint16(anon_sym_LBRACE),
	4198: uint16(45),
	4199: uint16(1),
	4200: uint16(anon_sym_BANG),
	4201: uint16(47),
	4202: uint16(1),
	4203: uint16(anon_sym_LBRACK),
	4204: uint16(49),
	4205: uint16(1),
	4206: uint16(anon_sym_DQUOTE),
	4207: uint16(51),
	4208: uint16(1),
	4209: uint16(sym_integer),
	4210: uint16(319),
	4211: uint16(1),
	4212: uint16(sym_identifier),
	4213: uint16(47),
	4214: uint16(1),
	4215: uint16(sym_expression),
	4216: uint16(53),
	4217: uint16(2),
	4218: uint16(anon_sym_true),
	4219: uint16(anon_sym_false),
	4220: uint16(41),
	4221: uint16(3),
	4222: uint16(sym_primary_expression),
	4223: uint16(sym_unary_expression),
	4224: uint16(sym_binary_expression),
	4225: uint16(43),
	4226: uint16(8),
	4227: uint16(sym_block),
	4228: uint16(sym_call_expression),
	4229: uint16(sym_array_access),
	4230: uint16(sym_scope_access),
	4231: uint16(sym_parenthesized_expression),
	4232: uint16(sym_list),
	4233: uint16(sym_string),
	4234: uint16(sym_boolean),
	4235: uint16(12),
	4236: uint16(3),
	4237: uint16(1),
	4238: uint16(sym_comment),
	4239: uint16(35),
	4240: uint16(1),
	4241: uint16(anon_sym_LPAREN),
	4242: uint16(41),
	4243: uint16(1),
	4244: uint16(anon_sym_LBRACE),
	4245: uint16(45),
	4246: uint16(1),
	4247: uint16(anon_sym_BANG),
	4248: uint16(47),
	4249: uint16(1),
	4250: uint16(anon_sym_LBRACK),
	4251: uint16(49),
	4252: uint16(1),
	4253: uint16(anon_sym_DQUOTE),
	4254: uint16(51),
	4255: uint16(1),
	4256: uint16(sym_integer),
	4257: uint16(319),
	4258: uint16(1),
	4259: uint16(sym_identifier),
	4260: uint16(46),
	4261: uint16(1),
	4262: uint16(sym_expression),
	4263: uint16(53),
	4264: uint16(2),
	4265: uint16(anon_sym_true),
	4266: uint16(anon_sym_false),
	4267: uint16(41),
	4268: uint16(3),
	4269: uint16(sym_primary_expression),
	4270: uint16(sym_unary_expression),
	4271: uint16(sym_binary_expression),
	4272: uint16(43),
	4273: uint16(8),
	4274: uint16(sym_block),
	4275: uint16(sym_call_expression),
	4276: uint16(sym_array_access),
	4277: uint16(sym_scope_access),
	4278: uint16(sym_parenthesized_expression),
	4279: uint16(sym_list),
	4280: uint16(sym_string),
	4281: uint16(sym_boolean),
	4282: uint16(12),
	4283: uint16(3),
	4284: uint16(1),
	4285: uint16(sym_comment),
	4286: uint16(265),
	4287: uint16(1),
	4288: uint16(sym_identifier),
	4289: uint16(267),
	4290: uint16(1),
	4291: uint16(anon_sym_LPAREN),
	4292: uint16(269),
	4293: uint16(1),
	4294: uint16(anon_sym_LBRACE),
	4295: uint16(271),
	4296: uint16(1),
	4297: uint16(anon_sym_BANG),
	4298: uint16(273),
	4299: uint16(1),
	4300: uint16(anon_sym_LBRACK),
	4301: uint16(277),
	4302: uint16(1),
	4303: uint16(anon_sym_DQUOTE),
	4304: uint16(279),
	4305: uint16(1),
	4306: uint16(sym_integer),
	4307: uint16(184),
	4308: uint16(1),
	4309: uint16(sym_expression),
	4310: uint16(281),
	4311: uint16(2),
	4312: uint16(anon_sym_true),
	4313: uint16(anon_sym_false),
	4314: uint16(160),
	4315: uint16(3),
	4316: uint16(sym_primary_expression),
	4317: uint16(sym_unary_expression),
	4318: uint16(sym_binary_expression),
	4319: uint16(163),
	4320: uint16(8),
	4321: uint16(sym_block),
	4322: uint16(sym_call_expression),
	4323: uint16(sym_array_access),
	4324: uint16(sym_scope_access),
	4325: uint16(sym_parenthesized_expression),
	4326: uint16(sym_list),
	4327: uint16(sym_string),
	4328: uint16(sym_boolean),
	4329: uint16(12),
	4330: uint16(3),
	4331: uint16(1),
	4332: uint16(sym_comment),
	4333: uint16(265),
	4334: uint16(1),
	4335: uint16(sym_identifier),
	4336: uint16(267),
	4337: uint16(1),
	4338: uint16(anon_sym_LPAREN),
	4339: uint16(269),
	4340: uint16(1),
	4341: uint16(anon_sym_LBRACE),
	4342: uint16(271),
	4343: uint16(1),
	4344: uint16(anon_sym_BANG),
	4345: uint16(273),
	4346: uint16(1),
	4347: uint16(anon_sym_LBRACK),
	4348: uint16(277),
	4349: uint16(1),
	4350: uint16(anon_sym_DQUOTE),
	4351: uint16(279),
	4352: uint16(1),
	4353: uint16(sym_integer),
	4354: uint16(152),
	4355: uint16(1),
	4356: uint16(sym_expression),
	4357: uint16(281),
	4358: uint16(2),
	4359: uint16(anon_sym_true),
	4360: uint16(anon_sym_false),
	4361: uint16(160),
	4362: uint16(3),
	4363: uint16(sym_primary_expression),
	4364: uint16(sym_unary_expression),
	4365: uint16(sym_binary_expression),
	4366: uint16(163),
	4367: uint16(8),
	4368: uint16(sym_block),
	4369: uint16(sym_call_expression),
	4370: uint16(sym_array_access),
	4371: uint16(sym_scope_access),
	4372: uint16(sym_parenthesized_expression),
	4373: uint16(sym_list),
	4374: uint16(sym_string),
	4375: uint16(sym_boolean),
	4376: uint16(12),
	4377: uint16(3),
	4378: uint16(1),
	4379: uint16(sym_comment),
	4380: uint16(265),
	4381: uint16(1),
	4382: uint16(sym_identifier),
	4383: uint16(267),
	4384: uint16(1),
	4385: uint16(anon_sym_LPAREN),
	4386: uint16(269),
	4387: uint16(1),
	4388: uint16(anon_sym_LBRACE),
	4389: uint16(271),
	4390: uint16(1),
	4391: uint16(anon_sym_BANG),
	4392: uint16(273),
	4393: uint16(1),
	4394: uint16(anon_sym_LBRACK),
	4395: uint16(277),
	4396: uint16(1),
	4397: uint16(anon_sym_DQUOTE),
	4398: uint16(279),
	4399: uint16(1),
	4400: uint16(sym_integer),
	4401: uint16(171),
	4402: uint16(1),
	4403: uint16(sym_expression),
	4404: uint16(281),
	4405: uint16(2),
	4406: uint16(anon_sym_true),
	4407: uint16(anon_sym_false),
	4408: uint16(160),
	4409: uint16(3),
	4410: uint16(sym_primary_expression),
	4411: uint16(sym_unary_expression),
	4412: uint16(sym_binary_expression),
	4413: uint16(163),
	4414: uint16(8),
	4415: uint16(sym_block),
	4416: uint16(sym_call_expression),
	4417: uint16(sym_array_access),
	4418: uint16(sym_scope_access),
	4419: uint16(sym_parenthesized_expression),
	4420: uint16(sym_list),
	4421: uint16(sym_string),
	4422: uint16(sym_boolean),
	4423: uint16(13),
	4424: uint16(3),
	4425: uint16(1),
	4426: uint16(sym_comment),
	4427: uint16(267),
	4428: uint16(1),
	4429: uint16(anon_sym_LPAREN),
	4430: uint16(269),
	4431: uint16(1),
	4432: uint16(anon_sym_LBRACE),
	4433: uint16(271),
	4434: uint16(1),
	4435: uint16(anon_sym_BANG),
	4436: uint16(273),
	4437: uint16(1),
	4438: uint16(anon_sym_LBRACK),
	4439: uint16(277),
	4440: uint16(1),
	4441: uint16(anon_sym_DQUOTE),
	4442: uint16(279),
	4443: uint16(1),
	4444: uint16(sym_integer),
	4445: uint16(321),
	4446: uint16(1),
	4447: uint16(sym_identifier),
	4448: uint16(189),
	4449: uint16(1),
	4450: uint16(sym_expression),
	4451: uint16(281),
	4452: uint16(2),
	4453: uint16(anon_sym_true),
	4454: uint16(anon_sym_false),
	4455: uint16(168),
	4456: uint16(2),
	4457: uint16(sym_array_access),
	4458: uint16(sym_scope_access),
	4459: uint16(160),
	4460: uint16(3),
	4461: uint16(sym_primary_expression),
	4462: uint16(sym_unary_expression),
	4463: uint16(sym_binary_expression),
	4464: uint16(163),
	4465: uint16(6),
	4466: uint16(sym_block),
	4467: uint16(sym_call_expression),
	4468: uint16(sym_parenthesized_expression),
	4469: uint16(sym_list),
	4470: uint16(sym_string),
	4471: uint16(sym_boolean),
	4472: uint16(12),
	4473: uint16(3),
	4474: uint16(1),
	4475: uint16(sym_comment),
	4476: uint16(265),
	4477: uint16(1),
	4478: uint16(sym_identifier),
	4479: uint16(267),
	4480: uint16(1),
	4481: uint16(anon_sym_LPAREN),
	4482: uint16(269),
	4483: uint16(1),
	4484: uint16(anon_sym_LBRACE),
	4485: uint16(271),
	4486: uint16(1),
	4487: uint16(anon_sym_BANG),
	4488: uint16(273),
	4489: uint16(1),
	4490: uint16(anon_sym_LBRACK),
	4491: uint16(277),
	4492: uint16(1),
	4493: uint16(anon_sym_DQUOTE),
	4494: uint16(279),
	4495: uint16(1),
	4496: uint16(sym_integer),
	4497: uint16(185),
	4498: uint16(1),
	4499: uint16(sym_expression),
	4500: uint16(281),
	4501: uint16(2),
	4502: uint16(anon_sym_true),
	4503: uint16(anon_sym_false),
	4504: uint16(160),
	4505: uint16(3),
	4506: uint16(sym_primary_expression),
	4507: uint16(sym_unary_expression),
	4508: uint16(sym_binary_expression),
	4509: uint16(163),
	4510: uint16(8),
	4511: uint16(sym_block),
	4512: uint16(sym_call_expression),
	4513: uint16(sym_array_access),
	4514: uint16(sym_scope_access),
	4515: uint16(sym_parenthesized_expression),
	4516: uint16(sym_list),
	4517: uint16(sym_string),
	4518: uint16(sym_boolean),
	4519: uint16(12),
	4520: uint16(3),
	4521: uint16(1),
	4522: uint16(sym_comment),
	4523: uint16(265),
	4524: uint16(1),
	4525: uint16(sym_identifier),
	4526: uint16(267),
	4527: uint16(1),
	4528: uint16(anon_sym_LPAREN),
	4529: uint16(269),
	4530: uint16(1),
	4531: uint16(anon_sym_LBRACE),
	4532: uint16(271),
	4533: uint16(1),
	4534: uint16(anon_sym_BANG),
	4535: uint16(273),
	4536: uint16(1),
	4537: uint16(anon_sym_LBRACK),
	4538: uint16(277),
	4539: uint16(1),
	4540: uint16(anon_sym_DQUOTE),
	4541: uint16(279),
	4542: uint16(1),
	4543: uint16(sym_integer),
	4544: uint16(170),
	4545: uint16(1),
	4546: uint16(sym_expression),
	4547: uint16(281),
	4548: uint16(2),
	4549: uint16(anon_sym_true),
	4550: uint16(anon_sym_false),
	4551: uint16(160),
	4552: uint16(3),
	4553: uint16(sym_primary_expression),
	4554: uint16(sym_unary_expression),
	4555: uint16(sym_binary_expression),
	4556: uint16(163),
	4557: uint16(8),
	4558: uint16(sym_block),
	4559: uint16(sym_call_expression),
	4560: uint16(sym_array_access),
	4561: uint16(sym_scope_access),
	4562: uint16(sym_parenthesized_expression),
	4563: uint16(sym_list),
	4564: uint16(sym_string),
	4565: uint16(sym_boolean),
	4566: uint16(12),
	4567: uint16(3),
	4568: uint16(1),
	4569: uint16(sym_comment),
	4570: uint16(11),
	4571: uint16(1),
	4572: uint16(anon_sym_LPAREN),
	4573: uint16(17),
	4574: uint16(1),
	4575: uint16(anon_sym_LBRACE),
	4576: uint16(19),
	4577: uint16(1),
	4578: uint16(anon_sym_BANG),
	4579: uint16(21),
	4580: uint16(1),
	4581: uint16(anon_sym_LBRACK),
	4582: uint16(23),
	4583: uint16(1),
	4584: uint16(anon_sym_DQUOTE),
	4585: uint16(25),
	4586: uint16(1),
	4587: uint16(sym_integer),
	4588: uint16(317),
	4589: uint16(1),
	4590: uint16(sym_identifier),
	4591: uint16(61),
	4592: uint16(1),
	4593: uint16(sym_expression),
	4594: uint16(27),
	4595: uint16(2),
	4596: uint16(anon_sym_true),
	4597: uint16(anon_sym_false),
	4598: uint16(72),
	4599: uint16(3),
	4600: uint16(sym_primary_expression),
	4601: uint16(sym_unary_expression),
	4602: uint16(sym_binary_expression),
	4603: uint16(53),
	4604: uint16(8),
	4605: uint16(sym_block),
	4606: uint16(sym_call_expression),
	4607: uint16(sym_array_access),
	4608: uint16(sym_scope_access),
	4609: uint16(sym_parenthesized_expression),
	4610: uint16(sym_list),
	4611: uint16(sym_string),
	4612: uint16(sym_boolean),
	4613: uint16(5),
	4614: uint16(3),
	4615: uint16(1),
	4616: uint16(sym_comment),
	4617: uint16(269),
	4618: uint16(1),
	4619: uint16(anon_sym_LBRACE),
	4620: uint16(139),
	4621: uint16(1),
	4622: uint16(sym_block),
	4623: uint16(169),
	4624: uint16(2),
	4625: uint16(anon_sym_LT),
	4626: uint16(anon_sym_GT),
	4627: uint16(171),
	4628: uint16(13),
	4629: uint16(anon_sym_RPAREN),
	4630: uint16(anon_sym_COMMA),
	4631: uint16(anon_sym_PLUS),
	4632: uint16(anon_sym_DASH),
	4633: uint16(anon_sym_LT_EQ),
	4634: uint16(anon_sym_GT_EQ),
	4635: uint16(anon_sym_EQ_EQ),
	4636: uint16(anon_sym_BANG_EQ),
	4637: uint16(anon_sym_AMP_AMP),
	4638: uint16(anon_sym_PIPE_PIPE),
	4639: uint16(anon_sym_LBRACK),
	4640: uint16(anon_sym_RBRACK),
	4641: uint16(anon_sym_DOT),
	4642: uint16(5),
	4643: uint16(3),
	4644: uint16(1),
	4645: uint16(sym_comment),
	4646: uint16(269),
	4647: uint16(1),
	4648: uint16(anon_sym_LBRACE),
	4649: uint16(151),
	4650: uint16(1),
	4651: uint16(sym_block),
	4652: uint16(159),
	4653: uint16(2),
	4654: uint16(anon_sym_LT),
	4655: uint16(anon_sym_GT),
	4656: uint16(157),
	4657: uint16(13),
	4658: uint16(anon_sym_RPAREN),
	4659: uint16(anon_sym_COMMA),
	4660: uint16(anon_sym_PLUS),
	4661: uint16(anon_sym_DASH),
	4662: uint16(anon_sym_LT_EQ),
	4663: uint16(anon_sym_GT_EQ),
	4664: uint16(anon_sym_EQ_EQ),
	4665: uint16(anon_sym_BANG_EQ),
	4666: uint16(anon_sym_AMP_AMP),
	4667: uint16(anon_sym_PIPE_PIPE),
	4668: uint16(anon_sym_LBRACK),
	4669: uint16(anon_sym_RBRACK),
	4670: uint16(anon_sym_DOT),
	4671: uint16(5),
	4672: uint16(3),
	4673: uint16(1),
	4674: uint16(sym_comment),
	4675: uint16(269),
	4676: uint16(1),
	4677: uint16(anon_sym_LBRACE),
	4678: uint16(148),
	4679: uint16(1),
	4680: uint16(sym_block),
	4681: uint16(167),
	4682: uint16(2),
	4683: uint16(anon_sym_LT),
	4684: uint16(anon_sym_GT),
	4685: uint16(165),
	4686: uint16(13),
	4687: uint16(anon_sym_RPAREN),
	4688: uint16(anon_sym_COMMA),
	4689: uint16(anon_sym_PLUS),
	4690: uint16(anon_sym_DASH),
	4691: uint16(anon_sym_LT_EQ),
	4692: uint16(anon_sym_GT_EQ),
	4693: uint16(anon_sym_EQ_EQ),
	4694: uint16(anon_sym_BANG_EQ),
	4695: uint16(anon_sym_AMP_AMP),
	4696: uint16(anon_sym_PIPE_PIPE),
	4697: uint16(anon_sym_LBRACK),
	4698: uint16(anon_sym_RBRACK),
	4699: uint16(anon_sym_DOT),
	4700: uint16(5),
	4701: uint16(3),
	4702: uint16(1),
	4703: uint16(sym_comment),
	4704: uint16(269),
	4705: uint16(1),
	4706: uint16(anon_sym_LBRACE),
	4707: uint16(143),
	4708: uint16(1),
	4709: uint16(sym_block),
	4710: uint16(179),
	4711: uint16(2),
	4712: uint16(anon_sym_LT),
	4713: uint16(anon_sym_GT),
	4714: uint16(177),
	4715: uint16(13),
	4716: uint16(anon_sym_RPAREN),
	4717: uint16(anon_sym_COMMA),
	4718: uint16(anon_sym_PLUS),
	4719: uint16(anon_sym_DASH),
	4720: uint16(anon_sym_LT_EQ),
	4721: uint16(anon_sym_GT_EQ),
	4722: uint16(anon_sym_EQ_EQ),
	4723: uint16(anon_sym_BANG_EQ),
	4724: uint16(anon_sym_AMP_AMP),
	4725: uint16(anon_sym_PIPE_PIPE),
	4726: uint16(anon_sym_LBRACK),
	4727: uint16(anon_sym_RBRACK),
	4728: uint16(anon_sym_DOT),
	4729: uint16(5),
	4730: uint16(3),
	4731: uint16(1),
	4732: uint16(sym_comment),
	4733: uint16(327),
	4734: uint16(1),
	4735: uint16(anon_sym_else),
	4736: uint16(128),
	4737: uint16(2),
	4738: uint16(sym_else_statement),
	4739: uint16(aux_sym_if_statement_repeat1),
	4740: uint16(323),
	4741: uint16(6),
	4742: uint16(anon_sym_import),
	4743: uint16(anon_sym_if),
	4744: uint16(anon_sym_foreach),
	4745: uint16(anon_sym_true),
	4746: uint16(anon_sym_false),
	4747: uint16(sym_identifier),
	4748: uint16(325),
	4749: uint16(7),
	4750: uint16(anon_sym_LPAREN),
	4751: uint16(anon_sym_LBRACE),
	4752: uint16(anon_sym_RBRACE),
	4753: uint16(anon_sym_BANG),
	4754: uint16(anon_sym_LBRACK),
	4755: uint16(anon_sym_DQUOTE),
	4756: uint16(sym_integer),
	4757: uint16(5),
	4758: uint16(3),
	4759: uint16(1),
	4760: uint16(sym_comment),
	4761: uint16(334),
	4762: uint16(1),
	4763: uint16(anon_sym_else),
	4764: uint16(128),
	4765: uint16(2),
	4766: uint16(sym_else_statement),
	4767: uint16(aux_sym_if_statement_repeat1),
	4768: uint16(330),
	4769: uint16(6),
	4770: uint16(anon_sym_import),
	4771: uint16(anon_sym_if),
	4772: uint16(anon_sym_foreach),
	4773: uint16(anon_sym_true),
	4774: uint16(anon_sym_false),
	4775: uint16(sym_identifier),
	4776: uint16(332),
	4777: uint16(7),
	4778: uint16(anon_sym_LPAREN),
	4779: uint16(anon_sym_LBRACE),
	4780: uint16(anon_sym_RBRACE),
	4781: uint16(anon_sym_BANG),
	4782: uint16(anon_sym_LBRACK),
	4783: uint16(anon_sym_DQUOTE),
	4784: uint16(sym_integer),
	4785: uint16(5),
	4786: uint16(3),
	4787: uint16(1),
	4788: uint16(sym_comment),
	4789: uint16(334),
	4790: uint16(1),
	4791: uint16(anon_sym_else),
	4792: uint16(129),
	4793: uint16(2),
	4794: uint16(sym_else_statement),
	4795: uint16(aux_sym_if_statement_repeat1),
	4796: uint16(336),
	4797: uint16(6),
	4798: uint16(anon_sym_import),
	4799: uint16(anon_sym_if),
	4800: uint16(anon_sym_foreach),
	4801: uint16(anon_sym_true),
	4802: uint16(anon_sym_false),
	4803: uint16(sym_identifier),
	4804: uint16(338),
	4805: uint16(7),
	4806: uint16(anon_sym_LPAREN),
	4807: uint16(anon_sym_LBRACE),
	4808: uint16(anon_sym_RBRACE),
	4809: uint16(anon_sym_BANG),
	4810: uint16(anon_sym_LBRACK),
	4811: uint16(anon_sym_DQUOTE),
	4812: uint16(sym_integer),
	4813: uint16(5),
	4814: uint16(3),
	4815: uint16(1),
	4816: uint16(sym_comment),
	4817: uint16(340),
	4818: uint16(1),
	4819: uint16(anon_sym_else),
	4820: uint16(136),
	4821: uint16(2),
	4822: uint16(sym_else_statement),
	4823: uint16(aux_sym_if_statement_repeat1),
	4824: uint16(336),
	4825: uint16(6),
	4826: uint16(anon_sym_import),
	4827: uint16(anon_sym_if),
	4828: uint16(anon_sym_foreach),
	4829: uint16(anon_sym_true),
	4830: uint16(anon_sym_false),
	4831: uint16(sym_identifier),
	4832: uint16(338),
	4833: uint16(7),
	4835: uint16(anon_sym_LPAREN),
	4836: uint16(anon_sym_LBRACE),
	4837: uint16(anon_sym_BANG),
	4838: uint16(anon_sym_LBRACK),
	4839: uint16(anon_sym_DQUOTE),
	4840: uint16(sym_integer),
	4841: uint16(3),
	4842: uint16(3),
	4843: uint16(1),
	4844: uint16(sym_comment),
	4845: uint16(147),
	4846: uint16(2),
	4847: uint16(anon_sym_LT),
	4848: uint16(anon_sym_GT),
	4849: uint16(149),
	4850: uint16(14),
	4851: uint16(anon_sym_RPAREN),
	4852: uint16(anon_sym_COMMA),
	4853: uint16(anon_sym_RBRACE),
	4854: uint16(anon_sym_PLUS),
	4855: uint16(anon_sym_DASH),
	4856: uint16(anon_sym_LT_EQ),
	4857: uint16(anon_sym_GT_EQ),
	4858: uint16(anon_sym_EQ_EQ),
	4859: uint16(anon_sym_BANG_EQ),
	4860: uint16(anon_sym_AMP_AMP),
	4861: uint16(anon_sym_PIPE_PIPE),
	4862: uint16(anon_sym_LBRACK),
	4863: uint16(anon_sym_RBRACK),
	4864: uint16(anon_sym_DOT),
	4865: uint16(3),
	4866: uint16(3),
	4867: uint16(1),
	4868: uint16(sym_comment),
	4869: uint16(135),
	4870: uint16(2),
	4871: uint16(anon_sym_LT),
	4872: uint16(anon_sym_GT),
	4873: uint16(133),
	4874: uint16(14),
	4875: uint16(anon_sym_RPAREN),
	4876: uint16(anon_sym_COMMA),
	4877: uint16(anon_sym_RBRACE),
	4878: uint16(anon_sym_PLUS),
	4879: uint16(anon_sym_DASH),
	4880: uint16(anon_sym_LT_EQ),
	4881: uint16(anon_sym_GT_EQ),
	4882: uint16(anon_sym_EQ_EQ),
	4883: uint16(anon_sym_BANG_EQ),
	4884: uint16(anon_sym_AMP_AMP),
	4885: uint16(anon_sym_PIPE_PIPE),
	4886: uint16(anon_sym_LBRACK),
	4887: uint16(anon_sym_RBRACK),
	4888: uint16(anon_sym_DOT),
	4889: uint16(5),
	4890: uint16(3),
	4891: uint16(1),
	4892: uint16(sym_comment),
	4893: uint16(342),
	4894: uint16(1),
	4895: uint16(anon_sym_else),
	4896: uint16(134),
	4897: uint16(2),
	4898: uint16(sym_else_statement),
	4899: uint16(aux_sym_if_statement_repeat1),
	4900: uint16(323),
	4901: uint16(6),
	4902: uint16(anon_sym_import),
	4903: uint16(anon_sym_if),
	4904: uint16(anon_sym_foreach),
	4905: uint16(anon_sym_true),
	4906: uint16(anon_sym_false),
	4907: uint16(sym_identifier),
	4908: uint16(325),
	4909: uint16(7),
	4911: uint16(anon_sym_LPAREN),
	4912: uint16(anon_sym_LBRACE),
	4913: uint16(anon_sym_BANG),
	4914: uint16(anon_sym_LBRACK),
	4915: uint16(anon_sym_DQUOTE),
	4916: uint16(sym_integer),
	4917: uint16(4),
	4918: uint16(3),
	4919: uint16(1),
	4920: uint16(sym_comment),
	4921: uint16(345),
	4922: uint16(1),
	4923: uint16(anon_sym_LPAREN),
	4924: uint16(139),
	4925: uint16(2),
	4926: uint16(anon_sym_LT),
	4927: uint16(anon_sym_GT),
	4928: uint16(137),
	4929: uint16(13),
	4930: uint16(anon_sym_RPAREN),
	4931: uint16(anon_sym_COMMA),
	4932: uint16(anon_sym_PLUS),
	4933: uint16(anon_sym_DASH),
	4934: uint16(anon_sym_LT_EQ),
	4935: uint16(anon_sym_GT_EQ),
	4936: uint16(anon_sym_EQ_EQ),
	4937: uint16(anon_sym_BANG_EQ),
	4938: uint16(anon_sym_AMP_AMP),
	4939: uint16(anon_sym_PIPE_PIPE),
	4940: uint16(anon_sym_LBRACK),
	4941: uint16(anon_sym_RBRACK),
	4942: uint16(anon_sym_DOT),
	4943: uint16(5),
	4944: uint16(3),
	4945: uint16(1),
	4946: uint16(sym_comment),
	4947: uint16(340),
	4948: uint16(1),
	4949: uint16(anon_sym_else),
	4950: uint16(134),
	4951: uint16(2),
	4952: uint16(sym_else_statement),
	4953: uint16(aux_sym_if_statement_repeat1),
	4954: uint16(330),
	4955: uint16(6),
	4956: uint16(anon_sym_import),
	4957: uint16(anon_sym_if),
	4958: uint16(anon_sym_foreach),
	4959: uint16(anon_sym_true),
	4960: uint16(anon_sym_false),
	4961: uint16(sym_identifier),
	4962: uint16(332),
	4963: uint16(7),
	4965: uint16(anon_sym_LPAREN),
	4966: uint16(anon_sym_LBRACE),
	4967: uint16(anon_sym_BANG),
	4968: uint16(anon_sym_LBRACK),
	4969: uint16(anon_sym_DQUOTE),
	4970: uint16(sym_integer),
	4971: uint16(11),
	4972: uint16(3),
	4973: uint16(1),
	4974: uint16(sym_comment),
	4975: uint16(347),
	4976: uint16(1),
	4977: uint16(anon_sym_RPAREN),
	4978: uint16(349),
	4979: uint16(1),
	4980: uint16(anon_sym_COMMA),
	4981: uint16(357),
	4982: uint16(1),
	4983: uint16(anon_sym_AMP_AMP),
	4984: uint16(359),
	4985: uint16(1),
	4986: uint16(anon_sym_PIPE_PIPE),
	4987: uint16(361),
	4988: uint16(1),
	4989: uint16(anon_sym_LBRACK),
	4990: uint16(363),
	4991: uint16(1),
	4992: uint16(anon_sym_DOT),
	4993: uint16(202),
	4994: uint16(1),
	4995: uint16(aux_sym_call_expression_repeat1),
	4996: uint16(353),
	4997: uint16(2),
	4998: uint16(anon_sym_LT),
	4999: uint16(anon_sym_GT),
	5000: uint16(355),
	5001: uint16(2),
	5002: uint16(anon_sym_EQ_EQ),
	5003: uint16(anon_sym_BANG_EQ),
	5004: uint16(351),
	5005: uint16(4),
	5006: uint16(anon_sym_PLUS),
	5007: uint16(anon_sym_DASH),
	5008: uint16(anon_sym_LT_EQ),
	5009: uint16(anon_sym_GT_EQ),
	5010: uint16(7),
	5011: uint16(3),
	5012: uint16(1),
	5013: uint16(sym_comment),
	5014: uint16(361),
	5015: uint16(1),
	5016: uint16(anon_sym_LBRACK),
	5017: uint16(363),
	5018: uint16(1),
	5019: uint16(anon_sym_DOT),
	5020: uint16(353),
	5021: uint16(2),
	5022: uint16(anon_sym_LT),
	5023: uint16(anon_sym_GT),
	5024: uint16(355),
	5025: uint16(2),
	5026: uint16(anon_sym_EQ_EQ),
	5027: uint16(anon_sym_BANG_EQ),
	5028: uint16(351),
	5029: uint16(4),
	5030: uint16(anon_sym_PLUS),
	5031: uint16(anon_sym_DASH),
	5032: uint16(anon_sym_LT_EQ),
	5033: uint16(anon_sym_GT_EQ),
	5034: uint16(229),
	5035: uint16(5),
	5036: uint16(anon_sym_RPAREN),
	5037: uint16(anon_sym_COMMA),
	5038: uint16(anon_sym_AMP_AMP),
	5039: uint16(anon_sym_PIPE_PIPE),
	5040: uint16(anon_sym_RBRACK),
	5041: uint16(3),
	5042: uint16(3),
	5043: uint16(1),
	5044: uint16(sym_comment),
	5045: uint16(245),
	5046: uint16(2),
	5047: uint16(anon_sym_LT),
	5048: uint16(anon_sym_GT),
	5049: uint16(243),
	5050: uint16(13),
	5051: uint16(anon_sym_RPAREN),
	5052: uint16(anon_sym_COMMA),
	5053: uint16(anon_sym_PLUS),
	5054: uint16(anon_sym_DASH),
	5055: uint16(anon_sym_LT_EQ),
	5056: uint16(anon_sym_GT_EQ),
	5057: uint16(anon_sym_EQ_EQ),
	5058: uint16(anon_sym_BANG_EQ),
	5059: uint16(anon_sym_AMP_AMP),
	5060: uint16(anon_sym_PIPE_PIPE),
	5061: uint16(anon_sym_LBRACK),
	5062: uint16(anon_sym_RBRACK),
	5063: uint16(anon_sym_DOT),
	5064: uint16(3),
	5065: uint16(3),
	5066: uint16(1),
	5067: uint16(sym_comment),
	5068: uint16(231),
	5069: uint16(2),
	5070: uint16(anon_sym_LT),
	5071: uint16(anon_sym_GT),
	5072: uint16(233),
	5073: uint16(13),
	5074: uint16(anon_sym_RPAREN),
	5075: uint16(anon_sym_COMMA),
	5076: uint16(anon_sym_PLUS),
	5077: uint16(anon_sym_DASH),
	5078: uint16(anon_sym_LT_EQ),
	5079: uint16(anon_sym_GT_EQ),
	5080: uint16(anon_sym_EQ_EQ),
	5081: uint16(anon_sym_BANG_EQ),
	5082: uint16(anon_sym_AMP_AMP),
	5083: uint16(anon_sym_PIPE_PIPE),
	5084: uint16(anon_sym_LBRACK),
	5085: uint16(anon_sym_RBRACK),
	5086: uint16(anon_sym_DOT),
	5087: uint16(11),
	5088: uint16(3),
	5089: uint16(1),
	5090: uint16(sym_comment),
	5091: uint16(357),
	5092: uint16(1),
	5093: uint16(anon_sym_AMP_AMP),
	5094: uint16(359),
	5095: uint16(1),
	5096: uint16(anon_sym_PIPE_PIPE),
	5097: uint16(361),
	5098: uint16(1),
	5099: uint16(anon_sym_LBRACK),
	5100: uint16(363),
	5101: uint16(1),
	5102: uint16(anon_sym_DOT),
	5103: uint16(365),
	5104: uint16(1),
	5105: uint16(anon_sym_COMMA),
	5106: uint16(367),
	5107: uint16(1),
	5108: uint16(anon_sym_RBRACK),
	5109: uint16(205),
	5110: uint16(1),
	5111: uint16(aux_sym_call_expression_repeat1),
	5112: uint16(353),
	5113: uint16(2),
	5114: uint16(anon_sym_LT),
	5115: uint16(anon_sym_GT),
	5116: uint16(355),
	5117: uint16(2),
	5118: uint16(anon_sym_EQ_EQ),
	5119: uint16(anon_sym_BANG_EQ),
	5120: uint16(351),
	5121: uint16(4),
	5122: uint16(anon_sym_PLUS),
	5123: uint16(anon_sym_DASH),
	5124: uint16(anon_sym_LT_EQ),
	5125: uint16(anon_sym_GT_EQ),
	5126: uint16(3),
	5127: uint16(3),
	5128: uint16(1),
	5129: uint16(sym_comment),
	5130: uint16(239),
	5131: uint16(2),
	5132: uint16(anon_sym_LT),
	5133: uint16(anon_sym_GT),
	5134: uint16(241),
	5135: uint16(13),
	5136: uint16(anon_sym_RPAREN),
	5137: uint16(anon_sym_COMMA),
	5138: uint16(anon_sym_PLUS),
	5139: uint16(anon_sym_DASH),
	5140: uint16(anon_sym_LT_EQ),
	5141: uint16(anon_sym_GT_EQ),
	5142: uint16(anon_sym_EQ_EQ),
	5143: uint16(anon_sym_BANG_EQ),
	5144: uint16(anon_sym_AMP_AMP),
	5145: uint16(anon_sym_PIPE_PIPE),
	5146: uint16(anon_sym_LBRACK),
	5147: uint16(anon_sym_RBRACK),
	5148: uint16(anon_sym_DOT),
	5149: uint16(3),
	5150: uint16(3),
	5151: uint16(1),
	5152: uint16(sym_comment),
	5153: uint16(167),
	5154: uint16(2),
	5155: uint16(anon_sym_LT),
	5156: uint16(anon_sym_GT),
	5157: uint16(165),
	5158: uint16(13),
	5159: uint16(anon_sym_RPAREN),
	5160: uint16(anon_sym_COMMA),
	5161: uint16(anon_sym_PLUS),
	5162: uint16(anon_sym_DASH),
	5163: uint16(anon_sym_LT_EQ),
	5164: uint16(anon_sym_GT_EQ),
	5165: uint16(anon_sym_EQ_EQ),
	5166: uint16(anon_sym_BANG_EQ),
	5167: uint16(anon_sym_AMP_AMP),
	5168: uint16(anon_sym_PIPE_PIPE),
	5169: uint16(anon_sym_LBRACK),
	5170: uint16(anon_sym_RBRACK),
	5171: uint16(anon_sym_DOT),
	5172: uint16(3),
	5173: uint16(3),
	5174: uint16(1),
	5175: uint16(sym_comment),
	5176: uint16(223),
	5177: uint16(2),
	5178: uint16(anon_sym_LT),
	5179: uint16(anon_sym_GT),
	5180: uint16(225),
	5181: uint16(13),
	5182: uint16(anon_sym_RPAREN),
	5183: uint16(anon_sym_COMMA),
	5184: uint16(anon_sym_PLUS),
	5185: uint16(anon_sym_DASH),
	5186: uint16(anon_sym_LT_EQ),
	5187: uint16(anon_sym_GT_EQ),
	5188: uint16(anon_sym_EQ_EQ),
	5189: uint16(anon_sym_BANG_EQ),
	5190: uint16(anon_sym_AMP_AMP),
	5191: uint16(anon_sym_PIPE_PIPE),
	5192: uint16(anon_sym_LBRACK),
	5193: uint16(anon_sym_RBRACK),
	5194: uint16(anon_sym_DOT),
	5195: uint16(3),
	5196: uint16(3),
	5197: uint16(1),
	5198: uint16(sym_comment),
	5199: uint16(181),
	5200: uint16(2),
	5201: uint16(anon_sym_LT),
	5202: uint16(anon_sym_GT),
	5203: uint16(183),
	5204: uint16(13),
	5205: uint16(anon_sym_RPAREN),
	5206: uint16(anon_sym_COMMA),
	5207: uint16(anon_sym_PLUS),
	5208: uint16(anon_sym_DASH),
	5209: uint16(anon_sym_LT_EQ),
	5210: uint16(anon_sym_GT_EQ),
	5211: uint16(anon_sym_EQ_EQ),
	5212: uint16(anon_sym_BANG_EQ),
	5213: uint16(anon_sym_AMP_AMP),
	5214: uint16(anon_sym_PIPE_PIPE),
	5215: uint16(anon_sym_LBRACK),
	5216: uint16(anon_sym_RBRACK),
	5217: uint16(anon_sym_DOT),
	5218: uint16(3),
	5219: uint16(3),
	5220: uint16(1),
	5221: uint16(sym_comment),
	5222: uint16(161),
	5223: uint16(2),
	5224: uint16(anon_sym_LT),
	5225: uint16(anon_sym_GT),
	5226: uint16(163),
	5227: uint16(13),
	5228: uint16(anon_sym_RPAREN),
	5229: uint16(anon_sym_COMMA),
	5230: uint16(anon_sym_PLUS),
	5231: uint16(anon_sym_DASH),
	5232: uint16(anon_sym_LT_EQ),
	5233: uint16(anon_sym_GT_EQ),
	5234: uint16(anon_sym_EQ_EQ),
	5235: uint16(anon_sym_BANG_EQ),
	5236: uint16(anon_sym_AMP_AMP),
	5237: uint16(anon_sym_PIPE_PIPE),
	5238: uint16(anon_sym_LBRACK),
	5239: uint16(anon_sym_RBRACK),
	5240: uint16(anon_sym_DOT),
	5241: uint16(3),
	5242: uint16(3),
	5243: uint16(1),
	5244: uint16(sym_comment),
	5245: uint16(261),
	5246: uint16(2),
	5247: uint16(anon_sym_LT),
	5248: uint16(anon_sym_GT),
	5249: uint16(263),
	5250: uint16(13),
	5251: uint16(anon_sym_RPAREN),
	5252: uint16(anon_sym_COMMA),
	5253: uint16(anon_sym_PLUS),
	5254: uint16(anon_sym_DASH),
	5255: uint16(anon_sym_LT_EQ),
	5256: uint16(anon_sym_GT_EQ),
	5257: uint16(anon_sym_EQ_EQ),
	5258: uint16(anon_sym_BANG_EQ),
	5259: uint16(anon_sym_AMP_AMP),
	5260: uint16(anon_sym_PIPE_PIPE),
	5261: uint16(anon_sym_LBRACK),
	5262: uint16(anon_sym_RBRACK),
	5263: uint16(anon_sym_DOT),
	5264: uint16(3),
	5265: uint16(3),
	5266: uint16(1),
	5267: uint16(sym_comment),
	5268: uint16(159),
	5269: uint16(2),
	5270: uint16(anon_sym_LT),
	5271: uint16(anon_sym_GT),
	5272: uint16(157),
	5273: uint16(13),
	5274: uint16(anon_sym_RPAREN),
	5275: uint16(anon_sym_COMMA),
	5276: uint16(anon_sym_PLUS),
	5277: uint16(anon_sym_DASH),
	5278: uint16(anon_sym_LT_EQ),
	5279: uint16(anon_sym_GT_EQ),
	5280: uint16(anon_sym_EQ_EQ),
	5281: uint16(anon_sym_BANG_EQ),
	5282: uint16(anon_sym_AMP_AMP),
	5283: uint16(anon_sym_PIPE_PIPE),
	5284: uint16(anon_sym_LBRACK),
	5285: uint16(anon_sym_RBRACK),
	5286: uint16(anon_sym_DOT),
	5287: uint16(5),
	5288: uint16(3),
	5289: uint16(1),
	5290: uint16(sym_comment),
	5291: uint16(361),
	5292: uint16(1),
	5293: uint16(anon_sym_LBRACK),
	5294: uint16(363),
	5295: uint16(1),
	5296: uint16(anon_sym_DOT),
	5297: uint16(227),
	5298: uint16(2),
	5299: uint16(anon_sym_LT),
	5300: uint16(anon_sym_GT),
	5301: uint16(229),
	5302: uint16(11),
	5303: uint16(anon_sym_RPAREN),
	5304: uint16(anon_sym_COMMA),
	5305: uint16(anon_sym_PLUS),
	5306: uint16(anon_sym_DASH),
	5307: uint16(anon_sym_LT_EQ),
	5308: uint16(anon_sym_GT_EQ),
	5309: uint16(anon_sym_EQ_EQ),
	5310: uint16(anon_sym_BANG_EQ),
	5311: uint16(anon_sym_AMP_AMP),
	5312: uint16(anon_sym_PIPE_PIPE),
	5313: uint16(anon_sym_RBRACK),
	5314: uint16(6),
	5315: uint16(3),
	5316: uint16(1),
	5317: uint16(sym_comment),
	5318: uint16(361),
	5319: uint16(1),
	5320: uint16(anon_sym_LBRACK),
	5321: uint16(363),
	5322: uint16(1),
	5323: uint16(anon_sym_DOT),
	5324: uint16(353),
	5325: uint16(2),
	5326: uint16(anon_sym_LT),
	5327: uint16(anon_sym_GT),
	5328: uint16(351),
	5329: uint16(4),
	5330: uint16(anon_sym_PLUS),
	5331: uint16(anon_sym_DASH),
	5332: uint16(anon_sym_LT_EQ),
	5333: uint16(anon_sym_GT_EQ),
	5334: uint16(229),
	5335: uint16(7),
	5336: uint16(anon_sym_RPAREN),
	5337: uint16(anon_sym_COMMA),
	5338: uint16(anon_sym_EQ_EQ),
	5339: uint16(anon_sym_BANG_EQ),
	5340: uint16(anon_sym_AMP_AMP),
	5341: uint16(anon_sym_PIPE_PIPE),
	5342: uint16(anon_sym_RBRACK),
	5343: uint16(3),
	5344: uint16(3),
	5345: uint16(1),
	5346: uint16(sym_comment),
	5347: uint16(169),
	5348: uint16(2),
	5349: uint16(anon_sym_LT),
	5350: uint16(anon_sym_GT),
	5351: uint16(171),
	5352: uint16(13),
	5353: uint16(anon_sym_RPAREN),
	5354: uint16(anon_sym_COMMA),
	5355: uint16(anon_sym_PLUS),
	5356: uint16(anon_sym_DASH),
	5357: uint16(anon_sym_LT_EQ),
	5358: uint16(anon_sym_GT_EQ),
	5359: uint16(anon_sym_EQ_EQ),
	5360: uint16(anon_sym_BANG_EQ),
	5361: uint16(anon_sym_AMP_AMP),
	5362: uint16(anon_sym_PIPE_PIPE),
	5363: uint16(anon_sym_LBRACK),
	5364: uint16(anon_sym_RBRACK),
	5365: uint16(anon_sym_DOT),
	5366: uint16(9),
	5367: uint16(3),
	5368: uint16(1),
	5369: uint16(sym_comment),
	5370: uint16(357),
	5371: uint16(1),
	5372: uint16(anon_sym_AMP_AMP),
	5373: uint16(359),
	5374: uint16(1),
	5375: uint16(anon_sym_PIPE_PIPE),
	5376: uint16(361),
	5377: uint16(1),
	5378: uint16(anon_sym_LBRACK),
	5379: uint16(363),
	5380: uint16(1),
	5381: uint16(anon_sym_DOT),
	5382: uint16(353),
	5383: uint16(2),
	5384: uint16(anon_sym_LT),
	5385: uint16(anon_sym_GT),
	5386: uint16(355),
	5387: uint16(2),
	5388: uint16(anon_sym_EQ_EQ),
	5389: uint16(anon_sym_BANG_EQ),
	5390: uint16(369),
	5391: uint16(3),
	5392: uint16(anon_sym_RPAREN),
	5393: uint16(anon_sym_COMMA),
	5394: uint16(anon_sym_RBRACK),
	5395: uint16(351),
	5396: uint16(4),
	5397: uint16(anon_sym_PLUS),
	5398: uint16(anon_sym_DASH),
	5399: uint16(anon_sym_LT_EQ),
	5400: uint16(anon_sym_GT_EQ),
	5401: uint16(11),
	5402: uint16(3),
	5403: uint16(1),
	5404: uint16(sym_comment),
	5405: uint16(357),
	5406: uint16(1),
	5407: uint16(anon_sym_AMP_AMP),
	5408: uint16(359),
	5409: uint16(1),
	5410: uint16(anon_sym_PIPE_PIPE),
	5411: uint16(361),
	5412: uint16(1),
	5413: uint16(anon_sym_LBRACK),
	5414: uint16(363),
	5415: uint16(1),
	5416: uint16(anon_sym_DOT),
	5417: uint16(371),
	5418: uint16(1),
	5419: uint16(anon_sym_COMMA),
	5420: uint16(373),
	5421: uint16(1),
	5422: uint16(anon_sym_RBRACK),
	5423: uint16(200),
	5424: uint16(1),
	5425: uint16(aux_sym_call_expression_repeat1),
	5426: uint16(353),
	5427: uint16(2),
	5428: uint16(anon_sym_LT),
	5429: uint16(anon_sym_GT),
	5430: uint16(355),
	5431: uint16(2),
	5432: uint16(anon_sym_EQ_EQ),
	5433: uint16(anon_sym_BANG_EQ),
	5434: uint16(351),
	5435: uint16(4),
	5436: uint16(anon_sym_PLUS),
	5437: uint16(anon_sym_DASH),
	5438: uint16(anon_sym_LT_EQ),
	5439: uint16(anon_sym_GT_EQ),
	5440: uint16(8),
	5441: uint16(3),
	5442: uint16(1),
	5443: uint16(sym_comment),
	5444: uint16(357),
	5445: uint16(1),
	5446: uint16(anon_sym_AMP_AMP),
	5447: uint16(361),
	5448: uint16(1),
	5449: uint16(anon_sym_LBRACK),
	5450: uint16(363),
	5451: uint16(1),
	5452: uint16(anon_sym_DOT),
	5453: uint16(353),
	5454: uint16(2),
	5455: uint16(anon_sym_LT),
	5456: uint16(anon_sym_GT),
	5457: uint16(355),
	5458: uint16(2),
	5459: uint16(anon_sym_EQ_EQ),
	5460: uint16(anon_sym_BANG_EQ),
	5461: uint16(229),
	5462: uint16(4),
	5463: uint16(anon_sym_RPAREN),
	5464: uint16(anon_sym_COMMA),
	5465: uint16(anon_sym_PIPE_PIPE),
	5466: uint16(anon_sym_RBRACK),
	5467: uint16(351),
	5468: uint16(4),
	5469: uint16(anon_sym_PLUS),
	5470: uint16(anon_sym_DASH),
	5471: uint16(anon_sym_LT_EQ),
	5472: uint16(anon_sym_GT_EQ),
	5473: uint16(11),
	5474: uint16(3),
	5475: uint16(1),
	5476: uint16(sym_comment),
	5477: uint16(357),
	5478: uint16(1),
	5479: uint16(anon_sym_AMP_AMP),
	5480: uint16(359),
	5481: uint16(1),
	5482: uint16(anon_sym_PIPE_PIPE),
	5483: uint16(361),
	5484: uint16(1),
	5485: uint16(anon_sym_LBRACK),
	5486: uint16(363),
	5487: uint16(1),
	5488: uint16(anon_sym_DOT),
	5489: uint16(375),
	5490: uint16(1),
	5491: uint16(anon_sym_RPAREN),
	5492: uint16(377),
	5493: uint16(1),
	5494: uint16(anon_sym_COMMA),
	5495: uint16(201),
	5496: uint16(1),
	5497: uint16(aux_sym_call_expression_repeat1),
	5498: uint16(353),
	5499: uint16(2),
	5500: uint16(anon_sym_LT),
	5501: uint16(anon_sym_GT),
	5502: uint16(355),
	5503: uint16(2),
	5504: uint16(anon_sym_EQ_EQ),
	5505: uint16(anon_sym_BANG_EQ),
	5506: uint16(351),
	5507: uint16(4),
	5508: uint16(anon_sym_PLUS),
	5509: uint16(anon_sym_DASH),
	5510: uint16(anon_sym_LT_EQ),
	5511: uint16(anon_sym_GT_EQ),
	5512: uint16(3),
	5513: uint16(3),
	5514: uint16(1),
	5515: uint16(sym_comment),
	5516: uint16(185),
	5517: uint16(2),
	5518: uint16(anon_sym_LT),
	5519: uint16(anon_sym_GT),
	5520: uint16(187),
	5521: uint16(13),
	5522: uint16(anon_sym_RPAREN),
	5523: uint16(anon_sym_COMMA),
	5524: uint16(anon_sym_PLUS),
	5525: uint16(anon_sym_DASH),
	5526: uint16(anon_sym_LT_EQ),
	5527: uint16(anon_sym_GT_EQ),
	5528: uint16(anon_sym_EQ_EQ),
	5529: uint16(anon_sym_BANG_EQ),
	5530: uint16(anon_sym_AMP_AMP),
	5531: uint16(anon_sym_PIPE_PIPE),
	5532: uint16(anon_sym_LBRACK),
	5533: uint16(anon_sym_RBRACK),
	5534: uint16(anon_sym_DOT),
	5535: uint16(3),
	5536: uint16(3),
	5537: uint16(1),
	5538: uint16(sym_comment),
	5539: uint16(189),
	5540: uint16(2),
	5541: uint16(anon_sym_LT),
	5542: uint16(anon_sym_GT),
	5543: uint16(191),
	5544: uint16(13),
	5545: uint16(anon_sym_RPAREN),
	5546: uint16(anon_sym_COMMA),
	5547: uint16(anon_sym_PLUS),
	5548: uint16(anon_sym_DASH),
	5549: uint16(anon_sym_LT_EQ),
	5550: uint16(anon_sym_GT_EQ),
	5551: uint16(anon_sym_EQ_EQ),
	5552: uint16(anon_sym_BANG_EQ),
	5553: uint16(anon_sym_AMP_AMP),
	5554: uint16(anon_sym_PIPE_PIPE),
	5555: uint16(anon_sym_LBRACK),
	5556: uint16(anon_sym_RBRACK),
	5557: uint16(anon_sym_DOT),
	5558: uint16(3),
	5559: uint16(3),
	5560: uint16(1),
	5561: uint16(sym_comment),
	5562: uint16(195),
	5563: uint16(2),
	5564: uint16(anon_sym_LT),
	5565: uint16(anon_sym_GT),
	5566: uint16(193),
	5567: uint16(13),
	5568: uint16(anon_sym_RPAREN),
	5569: uint16(anon_sym_COMMA),
	5570: uint16(anon_sym_PLUS),
	5571: uint16(anon_sym_DASH),
	5572: uint16(anon_sym_LT_EQ),
	5573: uint16(anon_sym_GT_EQ),
	5574: uint16(anon_sym_EQ_EQ),
	5575: uint16(anon_sym_BANG_EQ),
	5576: uint16(anon_sym_AMP_AMP),
	5577: uint16(anon_sym_PIPE_PIPE),
	5578: uint16(anon_sym_LBRACK),
	5579: uint16(anon_sym_RBRACK),
	5580: uint16(anon_sym_DOT),
	5581: uint16(3),
	5582: uint16(3),
	5583: uint16(1),
	5584: uint16(sym_comment),
	5585: uint16(175),
	5586: uint16(2),
	5587: uint16(anon_sym_LT),
	5588: uint16(anon_sym_GT),
	5589: uint16(173),
	5590: uint16(13),
	5591: uint16(anon_sym_RPAREN),
	5592: uint16(anon_sym_COMMA),
	5593: uint16(anon_sym_PLUS),
	5594: uint16(anon_sym_DASH),
	5595: uint16(anon_sym_LT_EQ),
	5596: uint16(anon_sym_GT_EQ),
	5597: uint16(anon_sym_EQ_EQ),
	5598: uint16(anon_sym_BANG_EQ),
	5599: uint16(anon_sym_AMP_AMP),
	5600: uint16(anon_sym_PIPE_PIPE),
	5601: uint16(anon_sym_LBRACK),
	5602: uint16(anon_sym_RBRACK),
	5603: uint16(anon_sym_DOT),
	5604: uint16(3),
	5605: uint16(3),
	5606: uint16(1),
	5607: uint16(sym_comment),
	5608: uint16(197),
	5609: uint16(2),
	5610: uint16(anon_sym_LT),
	5611: uint16(anon_sym_GT),
	5612: uint16(199),
	5613: uint16(13),
	5614: uint16(anon_sym_RPAREN),
	5615: uint16(anon_sym_COMMA),
	5616: uint16(anon_sym_PLUS),
	5617: uint16(anon_sym_DASH),
	5618: uint16(anon_sym_LT_EQ),
	5619: uint16(anon_sym_GT_EQ),
	5620: uint16(anon_sym_EQ_EQ),
	5621: uint16(anon_sym_BANG_EQ),
	5622: uint16(anon_sym_AMP_AMP),
	5623: uint16(anon_sym_PIPE_PIPE),
	5624: uint16(anon_sym_LBRACK),
	5625: uint16(anon_sym_RBRACK),
	5626: uint16(anon_sym_DOT),
	5627: uint16(11),
	5628: uint16(3),
	5629: uint16(1),
	5630: uint16(sym_comment),
	5631: uint16(357),
	5632: uint16(1),
	5633: uint16(anon_sym_AMP_AMP),
	5634: uint16(359),
	5635: uint16(1),
	5636: uint16(anon_sym_PIPE_PIPE),
	5637: uint16(361),
	5638: uint16(1),
	5639: uint16(anon_sym_LBRACK),
	5640: uint16(363),
	5641: uint16(1),
	5642: uint16(anon_sym_DOT),
	5643: uint16(379),
	5644: uint16(1),
	5645: uint16(anon_sym_COMMA),
	5646: uint16(381),
	5647: uint16(1),
	5648: uint16(anon_sym_RBRACK),
	5649: uint16(203),
	5650: uint16(1),
	5651: uint16(aux_sym_call_expression_repeat1),
	5652: uint16(353),
	5653: uint16(2),
	5654: uint16(anon_sym_LT),
	5655: uint16(anon_sym_GT),
	5656: uint16(355),
	5657: uint16(2),
	5658: uint16(anon_sym_EQ_EQ),
	5659: uint16(anon_sym_BANG_EQ),
	5660: uint16(351),
	5661: uint16(4),
	5662: uint16(anon_sym_PLUS),
	5663: uint16(anon_sym_DASH),
	5664: uint16(anon_sym_LT_EQ),
	5665: uint16(anon_sym_GT_EQ),
	5666: uint16(3),
	5667: uint16(3),
	5668: uint16(1),
	5669: uint16(sym_comment),
	5670: uint16(201),
	5671: uint16(2),
	5672: uint16(anon_sym_LT),
	5673: uint16(anon_sym_GT),
	5674: uint16(203),
	5675: uint16(13),
	5676: uint16(anon_sym_RPAREN),
	5677: uint16(anon_sym_COMMA),
	5678: uint16(anon_sym_PLUS),
	5679: uint16(anon_sym_DASH),
	5680: uint16(anon_sym_LT_EQ),
	5681: uint16(anon_sym_GT_EQ),
	5682: uint16(anon_sym_EQ_EQ),
	5683: uint16(anon_sym_BANG_EQ),
	5684: uint16(anon_sym_AMP_AMP),
	5685: uint16(anon_sym_PIPE_PIPE),
	5686: uint16(anon_sym_LBRACK),
	5687: uint16(anon_sym_RBRACK),
	5688: uint16(anon_sym_DOT),
	5689: uint16(3),
	5690: uint16(3),
	5691: uint16(1),
	5692: uint16(sym_comment),
	5693: uint16(139),
	5694: uint16(2),
	5695: uint16(anon_sym_LT),
	5696: uint16(anon_sym_GT),
	5697: uint16(137),
	5698: uint16(13),
	5699: uint16(anon_sym_RPAREN),
	5700: uint16(anon_sym_COMMA),
	5701: uint16(anon_sym_PLUS),
	5702: uint16(anon_sym_DASH),
	5703: uint16(anon_sym_LT_EQ),
	5704: uint16(anon_sym_GT_EQ),
	5705: uint16(anon_sym_EQ_EQ),
	5706: uint16(anon_sym_BANG_EQ),
	5707: uint16(anon_sym_AMP_AMP),
	5708: uint16(anon_sym_PIPE_PIPE),
	5709: uint16(anon_sym_LBRACK),
	5710: uint16(anon_sym_RBRACK),
	5711: uint16(anon_sym_DOT),
	5712: uint16(11),
	5713: uint16(3),
	5714: uint16(1),
	5715: uint16(sym_comment),
	5716: uint16(357),
	5717: uint16(1),
	5718: uint16(anon_sym_AMP_AMP),
	5719: uint16(359),
	5720: uint16(1),
	5721: uint16(anon_sym_PIPE_PIPE),
	5722: uint16(361),
	5723: uint16(1),
	5724: uint16(anon_sym_LBRACK),
	5725: uint16(363),
	5726: uint16(1),
	5727: uint16(anon_sym_DOT),
	5728: uint16(383),
	5729: uint16(1),
	5730: uint16(anon_sym_RPAREN),
	5731: uint16(385),
	5732: uint16(1),
	5733: uint16(anon_sym_COMMA),
	5734: uint16(204),
	5735: uint16(1),
	5736: uint16(aux_sym_call_expression_repeat1),
	5737: uint16(353),
	5738: uint16(2),
	5739: uint16(anon_sym_LT),
	5740: uint16(anon_sym_GT),
	5741: uint16(355),
	5742: uint16(2),
	5743: uint16(anon_sym_EQ_EQ),
	5744: uint16(anon_sym_BANG_EQ),
	5745: uint16(351),
	5746: uint16(4),
	5747: uint16(anon_sym_PLUS),
	5748: uint16(anon_sym_DASH),
	5749: uint16(anon_sym_LT_EQ),
	5750: uint16(anon_sym_GT_EQ),
	5751: uint16(3),
	5752: uint16(3),
	5753: uint16(1),
	5754: uint16(sym_comment),
	5755: uint16(387),
	5756: uint16(7),
	5758: uint16(anon_sym_LPAREN),
	5759: uint16(anon_sym_LBRACE),
	5760: uint16(anon_sym_BANG),
	5761: uint16(anon_sym_LBRACK),
	5762: uint16(anon_sym_DQUOTE),
	5763: uint16(sym_integer),
	5764: uint16(389),
	5765: uint16(7),
	5766: uint16(anon_sym_import),
	5767: uint16(anon_sym_if),
	5768: uint16(anon_sym_else),
	5769: uint16(anon_sym_foreach),
	5770: uint16(anon_sym_true),
	5771: uint16(anon_sym_false),
	5772: uint16(sym_identifier),
	5773: uint16(5),
	5774: uint16(3),
	5775: uint16(1),
	5776: uint16(sym_comment),
	5777: uint16(345),
	5778: uint16(1),
	5779: uint16(anon_sym_LPAREN),
	5780: uint16(391),
	5781: uint16(1),
	5782: uint16(anon_sym_RBRACE),
	5783: uint16(139),
	5784: uint16(2),
	5785: uint16(anon_sym_LT),
	5786: uint16(anon_sym_GT),
	5787: uint16(137),
	5788: uint16(10),
	5789: uint16(anon_sym_PLUS),
	5790: uint16(anon_sym_DASH),
	5791: uint16(anon_sym_LT_EQ),
	5792: uint16(anon_sym_GT_EQ),
	5793: uint16(anon_sym_EQ_EQ),
	5794: uint16(anon_sym_BANG_EQ),
	5795: uint16(anon_sym_AMP_AMP),
	5796: uint16(anon_sym_PIPE_PIPE),
	5797: uint16(anon_sym_LBRACK),
	5798: uint16(anon_sym_DOT),
	5799: uint16(3),
	5800: uint16(3),
	5801: uint16(1),
	5802: uint16(sym_comment),
	5803: uint16(387),
	5804: uint16(7),
	5805: uint16(anon_sym_LPAREN),
	5806: uint16(anon_sym_LBRACE),
	5807: uint16(anon_sym_RBRACE),
	5808: uint16(anon_sym_BANG),
	5809: uint16(anon_sym_LBRACK),
	5810: uint16(anon_sym_DQUOTE),
	5811: uint16(sym_integer),
	5812: uint16(389),
	5813: uint16(7),
	5814: uint16(anon_sym_import),
	5815: uint16(anon_sym_if),
	5816: uint16(anon_sym_else),
	5817: uint16(anon_sym_foreach),
	5818: uint16(anon_sym_true),
	5819: uint16(anon_sym_false),
	5820: uint16(sym_identifier),
	5821: uint16(4),
	5822: uint16(3),
	5823: uint16(1),
	5824: uint16(sym_comment),
	5825: uint16(391),
	5826: uint16(1),
	5827: uint16(anon_sym_RBRACE),
	5828: uint16(139),
	5829: uint16(2),
	5830: uint16(anon_sym_LT),
	5831: uint16(anon_sym_GT),
	5832: uint16(137),
	5833: uint16(10),
	5834: uint16(anon_sym_PLUS),
	5835: uint16(anon_sym_DASH),
	5836: uint16(anon_sym_LT_EQ),
	5837: uint16(anon_sym_GT_EQ),
	5838: uint16(anon_sym_EQ_EQ),
	5839: uint16(anon_sym_BANG_EQ),
	5840: uint16(anon_sym_AMP_AMP),
	5841: uint16(anon_sym_PIPE_PIPE),
	5842: uint16(anon_sym_LBRACK),
	5843: uint16(anon_sym_DOT),
	5844: uint16(9),
	5845: uint16(3),
	5846: uint16(1),
	5847: uint16(sym_comment),
	5848: uint16(357),
	5849: uint16(1),
	5850: uint16(anon_sym_AMP_AMP),
	5851: uint16(359),
	5852: uint16(1),
	5853: uint16(anon_sym_PIPE_PIPE),
	5854: uint16(361),
	5855: uint16(1),
	5856: uint16(anon_sym_LBRACK),
	5857: uint16(363),
	5858: uint16(1),
	5859: uint16(anon_sym_DOT),
	5860: uint16(393),
	5861: uint16(1),
	5862: uint16(anon_sym_RPAREN),
	5863: uint16(353),
	5864: uint16(2),
	5865: uint16(anon_sym_LT),
	5866: uint16(anon_sym_GT),
	5867: uint16(355),
	5868: uint16(2),
	5869: uint16(anon_sym_EQ_EQ),
	5870: uint16(anon_sym_BANG_EQ),
	5871: uint16(351),
	5872: uint16(4),
	5873: uint16(anon_sym_PLUS),
	5874: uint16(anon_sym_DASH),
	5875: uint16(anon_sym_LT_EQ),
	5876: uint16(anon_sym_GT_EQ),
	5877: uint16(9),
	5878: uint16(3),
	5879: uint16(1),
	5880: uint16(sym_comment),
	5881: uint16(357),
	5882: uint16(1),
	5883: uint16(anon_sym_AMP_AMP),
	5884: uint16(359),
	5885: uint16(1),
	5886: uint16(anon_sym_PIPE_PIPE),
	5887: uint16(361),
	5888: uint16(1),
	5889: uint16(anon_sym_LBRACK),
	5890: uint16(363),
	5891: uint16(1),
	5892: uint16(anon_sym_DOT),
	5893: uint16(395),
	5894: uint16(1),
	5895: uint16(anon_sym_RPAREN),
	5896: uint16(353),
	5897: uint16(2),
	5898: uint16(anon_sym_LT),
	5899: uint16(anon_sym_GT),
	5900: uint16(355),
	5901: uint16(2),
	5902: uint16(anon_sym_EQ_EQ),
	5903: uint16(anon_sym_BANG_EQ),
	5904: uint16(351),
	5905: uint16(4),
	5906: uint16(anon_sym_PLUS),
	5907: uint16(anon_sym_DASH),
	5908: uint16(anon_sym_LT_EQ),
	5909: uint16(anon_sym_GT_EQ),
	5910: uint16(9),
	5911: uint16(3),
	5912: uint16(1),
	5913: uint16(sym_comment),
	5914: uint16(357),
	5915: uint16(1),
	5916: uint16(anon_sym_AMP_AMP),
	5917: uint16(359),
	5918: uint16(1),
	5919: uint16(anon_sym_PIPE_PIPE),
	5920: uint16(361),
	5921: uint16(1),
	5922: uint16(anon_sym_LBRACK),
	5923: uint16(363),
	5924: uint16(1),
	5925: uint16(anon_sym_DOT),
	5926: uint16(397),
	5927: uint16(1),
	5928: uint16(anon_sym_RPAREN),
	5929: uint16(353),
	5930: uint16(2),
	5931: uint16(anon_sym_LT),
	5932: uint16(anon_sym_GT),
	5933: uint16(355),
	5934: uint16(2),
	5935: uint16(anon_sym_EQ_EQ),
	5936: uint16(anon_sym_BANG_EQ),
	5937: uint16(351),
	5938: uint16(4),
	5939: uint16(anon_sym_PLUS),
	5940: uint16(anon_sym_DASH),
	5941: uint16(anon_sym_LT_EQ),
	5942: uint16(anon_sym_GT_EQ),
	5943: uint16(3),
	5944: uint16(3),
	5945: uint16(1),
	5946: uint16(sym_comment),
	5947: uint16(235),
	5948: uint16(6),
	5949: uint16(anon_sym_import),
	5950: uint16(anon_sym_if),
	5951: uint16(anon_sym_foreach),
	5952: uint16(anon_sym_true),
	5953: uint16(anon_sym_false),
	5954: uint16(sym_identifier),
	5955: uint16(237),
	5956: uint16(7),
	5958: uint16(anon_sym_LPAREN),
	5959: uint16(anon_sym_LBRACE),
	5960: uint16(anon_sym_BANG),
	5961: uint16(anon_sym_LBRACK),
	5962: uint16(anon_sym_DQUOTE),
	5963: uint16(sym_integer),
	5964: uint16(9),
	5965: uint16(3),
	5966: uint16(1),
	5967: uint16(sym_comment),
	5968: uint16(357),
	5969: uint16(1),
	5970: uint16(anon_sym_AMP_AMP),
	5971: uint16(359),
	5972: uint16(1),
	5973: uint16(anon_sym_PIPE_PIPE),
	5974: uint16(361),
	5975: uint16(1),
	5976: uint16(anon_sym_LBRACK),
	5977: uint16(363),
	5978: uint16(1),
	5979: uint16(anon_sym_DOT),
	5980: uint16(399),
	5981: uint16(1),
	5982: uint16(anon_sym_RPAREN),
	5983: uint16(353),
	5984: uint16(2),
	5985: uint16(anon_sym_LT),
	5986: uint16(anon_sym_GT),
	5987: uint16(355),
	5988: uint16(2),
	5989: uint16(anon_sym_EQ_EQ),
	5990: uint16(anon_sym_BANG_EQ),
	5991: uint16(351),
	5992: uint16(4),
	5993: uint16(anon_sym_PLUS),
	5994: uint16(anon_sym_DASH),
	5995: uint16(anon_sym_LT_EQ),
	5996: uint16(anon_sym_GT_EQ),
	5997: uint16(3),
	5998: uint16(3),
	5999: uint16(1),
	6000: uint16(sym_comment),
	6001: uint16(403),
	6002: uint16(6),
	6003: uint16(anon_sym_import),
	6004: uint16(anon_sym_if),
	6005: uint16(anon_sym_foreach),
	6006: uint16(anon_sym_true),
	6007: uint16(anon_sym_false),
	6008: uint16(sym_identifier),
	6009: uint16(401),
	6010: uint16(7),
	6012: uint16(anon_sym_LPAREN),
	6013: uint16(anon_sym_LBRACE),
	6014: uint16(anon_sym_BANG),
	6015: uint16(anon_sym_LBRACK),
	6016: uint16(anon_sym_DQUOTE),
	6017: uint16(sym_integer),
	6018: uint16(9),
	6019: uint16(3),
	6020: uint16(1),
	6021: uint16(sym_comment),
	6022: uint16(357),
	6023: uint16(1),
	6024: uint16(anon_sym_AMP_AMP),
	6025: uint16(359),
	6026: uint16(1),
	6027: uint16(anon_sym_PIPE_PIPE),
	6028: uint16(361),
	6029: uint16(1),
	6030: uint16(anon_sym_LBRACK),
	6031: uint16(363),
	6032: uint16(1),
	6033: uint16(anon_sym_DOT),
	6034: uint16(405),
	6035: uint16(1),
	6036: uint16(anon_sym_RBRACK),
	6037: uint16(353),
	6038: uint16(2),
	6039: uint16(anon_sym_LT),
	6040: uint16(anon_sym_GT),
	6041: uint16(355),
	6042: uint16(2),
	6043: uint16(anon_sym_EQ_EQ),
	6044: uint16(anon_sym_BANG_EQ),
	6045: uint16(351),
	6046: uint16(4),
	6047: uint16(anon_sym_PLUS),
	6048: uint16(anon_sym_DASH),
	6049: uint16(anon_sym_LT_EQ),
	6050: uint16(anon_sym_GT_EQ),
	6051: uint16(9),
	6052: uint16(3),
	6053: uint16(1),
	6054: uint16(sym_comment),
	6055: uint16(357),
	6056: uint16(1),
	6057: uint16(anon_sym_AMP_AMP),
	6058: uint16(359),
	6059: uint16(1),
	6060: uint16(anon_sym_PIPE_PIPE),
	6061: uint16(361),
	6062: uint16(1),
	6063: uint16(anon_sym_LBRACK),
	6064: uint16(363),
	6065: uint16(1),
	6066: uint16(anon_sym_DOT),
	6067: uint16(407),
	6068: uint16(1),
	6069: uint16(anon_sym_RPAREN),
	6070: uint16(353),
	6071: uint16(2),
	6072: uint16(anon_sym_LT),
	6073: uint16(anon_sym_GT),
	6074: uint16(355),
	6075: uint16(2),
	6076: uint16(anon_sym_EQ_EQ),
	6077: uint16(anon_sym_BANG_EQ),
	6078: uint16(351),
	6079: uint16(4),
	6080: uint16(anon_sym_PLUS),
	6081: uint16(anon_sym_DASH),
	6082: uint16(anon_sym_LT_EQ),
	6083: uint16(anon_sym_GT_EQ),
	6084: uint16(9),
	6085: uint16(3),
	6086: uint16(1),
	6087: uint16(sym_comment),
	6088: uint16(357),
	6089: uint16(1),
	6090: uint16(anon_sym_AMP_AMP),
	6091: uint16(359),
	6092: uint16(1),
	6093: uint16(anon_sym_PIPE_PIPE),
	6094: uint16(361),
	6095: uint16(1),
	6096: uint16(anon_sym_LBRACK),
	6097: uint16(363),
	6098: uint16(1),
	6099: uint16(anon_sym_DOT),
	6100: uint16(409),
	6101: uint16(1),
	6102: uint16(anon_sym_RBRACK),
	6103: uint16(353),
	6104: uint16(2),
	6105: uint16(anon_sym_LT),
	6106: uint16(anon_sym_GT),
	6107: uint16(355),
	6108: uint16(2),
	6109: uint16(anon_sym_EQ_EQ),
	6110: uint16(anon_sym_BANG_EQ),
	6111: uint16(351),
	6112: uint16(4),
	6113: uint16(anon_sym_PLUS),
	6114: uint16(anon_sym_DASH),
	6115: uint16(anon_sym_LT_EQ),
	6116: uint16(anon_sym_GT_EQ),
	6117: uint16(3),
	6118: uint16(3),
	6119: uint16(1),
	6120: uint16(sym_comment),
	6121: uint16(403),
	6122: uint16(6),
	6123: uint16(anon_sym_import),
	6124: uint16(anon_sym_if),
	6125: uint16(anon_sym_foreach),
	6126: uint16(anon_sym_true),
	6127: uint16(anon_sym_false),
	6128: uint16(sym_identifier),
	6129: uint16(401),
	6130: uint16(7),
	6131: uint16(anon_sym_LPAREN),
	6132: uint16(anon_sym_LBRACE),
	6133: uint16(anon_sym_RBRACE),
	6134: uint16(anon_sym_BANG),
	6135: uint16(anon_sym_LBRACK),
	6136: uint16(anon_sym_DQUOTE),
	6137: uint16(sym_integer),
	6138: uint16(3),
	6139: uint16(3),
	6140: uint16(1),
	6141: uint16(sym_comment),
	6142: uint16(235),
	6143: uint16(6),
	6144: uint16(anon_sym_import),
	6145: uint16(anon_sym_if),
	6146: uint16(anon_sym_foreach),
	6147: uint16(anon_sym_true),
	6148: uint16(anon_sym_false),
	6149: uint16(sym_identifier),
	6150: uint16(237),
	6151: uint16(7),
	6152: uint16(anon_sym_LPAREN),
	6153: uint16(anon_sym_LBRACE),
	6154: uint16(anon_sym_RBRACE),
	6155: uint16(anon_sym_BANG),
	6156: uint16(anon_sym_LBRACK),
	6157: uint16(anon_sym_DQUOTE),
	6158: uint16(sym_integer),
	6159: uint16(3),
	6160: uint16(3),
	6161: uint16(1),
	6162: uint16(sym_comment),
	6163: uint16(413),
	6164: uint16(6),
	6165: uint16(anon_sym_import),
	6166: uint16(anon_sym_if),
	6167: uint16(anon_sym_foreach),
	6168: uint16(anon_sym_true),
	6169: uint16(anon_sym_false),
	6170: uint16(sym_identifier),
	6171: uint16(411),
	6172: uint16(7),
	6174: uint16(anon_sym_LPAREN),
	6175: uint16(anon_sym_LBRACE),
	6176: uint16(anon_sym_BANG),
	6177: uint16(anon_sym_LBRACK),
	6178: uint16(anon_sym_DQUOTE),
	6179: uint16(sym_integer),
	6180: uint16(9),
	6181: uint16(3),
	6182: uint16(1),
	6183: uint16(sym_comment),
	6184: uint16(357),
	6185: uint16(1),
	6186: uint16(anon_sym_AMP_AMP),
	6187: uint16(359),
	6188: uint16(1),
	6189: uint16(anon_sym_PIPE_PIPE),
	6190: uint16(361),
	6191: uint16(1),
	6192: uint16(anon_sym_LBRACK),
	6193: uint16(363),
	6194: uint16(1),
	6195: uint16(anon_sym_DOT),
	6196: uint16(415),
	6197: uint16(1),
	6198: uint16(anon_sym_RPAREN),
	6199: uint16(353),
	6200: uint16(2),
	6201: uint16(anon_sym_LT),
	6202: uint16(anon_sym_GT),
	6203: uint16(355),
	6204: uint16(2),
	6205: uint16(anon_sym_EQ_EQ),
	6206: uint16(anon_sym_BANG_EQ),
	6207: uint16(351),
	6208: uint16(4),
	6209: uint16(anon_sym_PLUS),
	6210: uint16(anon_sym_DASH),
	6211: uint16(anon_sym_LT_EQ),
	6212: uint16(anon_sym_GT_EQ),
	6213: uint16(9),
	6214: uint16(3),
	6215: uint16(1),
	6216: uint16(sym_comment),
	6217: uint16(357),
	6218: uint16(1),
	6219: uint16(anon_sym_AMP_AMP),
	6220: uint16(359),
	6221: uint16(1),
	6222: uint16(anon_sym_PIPE_PIPE),
	6223: uint16(361),
	6224: uint16(1),
	6225: uint16(anon_sym_LBRACK),
	6226: uint16(363),
	6227: uint16(1),
	6228: uint16(anon_sym_DOT),
	6229: uint16(417),
	6230: uint16(1),
	6231: uint16(anon_sym_RPAREN),
	6232: uint16(353),
	6233: uint16(2),
	6234: uint16(anon_sym_LT),
	6235: uint16(anon_sym_GT),
	6236: uint16(355),
	6237: uint16(2),
	6238: uint16(anon_sym_EQ_EQ),
	6239: uint16(anon_sym_BANG_EQ),
	6240: uint16(351),
	6241: uint16(4),
	6242: uint16(anon_sym_PLUS),
	6243: uint16(anon_sym_DASH),
	6244: uint16(anon_sym_LT_EQ),
	6245: uint16(anon_sym_GT_EQ),
	6246: uint16(3),
	6247: uint16(3),
	6248: uint16(1),
	6249: uint16(sym_comment),
	6250: uint16(413),
	6251: uint16(6),
	6252: uint16(anon_sym_import),
	6253: uint16(anon_sym_if),
	6254: uint16(anon_sym_foreach),
	6255: uint16(anon_sym_true),
	6256: uint16(anon_sym_false),
	6257: uint16(sym_identifier),
	6258: uint16(411),
	6259: uint16(7),
	6260: uint16(anon_sym_LPAREN),
	6261: uint16(anon_sym_LBRACE),
	6262: uint16(anon_sym_RBRACE),
	6263: uint16(anon_sym_BANG),
	6264: uint16(anon_sym_LBRACK),
	6265: uint16(anon_sym_DQUOTE),
	6266: uint16(sym_integer),
	6267: uint16(9),
	6268: uint16(3),
	6269: uint16(1),
	6270: uint16(sym_comment),
	6271: uint16(357),
	6272: uint16(1),
	6273: uint16(anon_sym_AMP_AMP),
	6274: uint16(359),
	6275: uint16(1),
	6276: uint16(anon_sym_PIPE_PIPE),
	6277: uint16(361),
	6278: uint16(1),
	6279: uint16(anon_sym_LBRACK),
	6280: uint16(363),
	6281: uint16(1),
	6282: uint16(anon_sym_DOT),
	6283: uint16(419),
	6284: uint16(1),
	6285: uint16(anon_sym_RPAREN),
	6286: uint16(353),
	6287: uint16(2),
	6288: uint16(anon_sym_LT),
	6289: uint16(anon_sym_GT),
	6290: uint16(355),
	6291: uint16(2),
	6292: uint16(anon_sym_EQ_EQ),
	6293: uint16(anon_sym_BANG_EQ),
	6294: uint16(351),
	6295: uint16(4),
	6296: uint16(anon_sym_PLUS),
	6297: uint16(anon_sym_DASH),
	6298: uint16(anon_sym_LT_EQ),
	6299: uint16(anon_sym_GT_EQ),
	6300: uint16(9),
	6301: uint16(3),
	6302: uint16(1),
	6303: uint16(sym_comment),
	6304: uint16(357),
	6305: uint16(1),
	6306: uint16(anon_sym_AMP_AMP),
	6307: uint16(359),
	6308: uint16(1),
	6309: uint16(anon_sym_PIPE_PIPE),
	6310: uint16(361),
	6311: uint16(1),
	6312: uint16(anon_sym_LBRACK),
	6313: uint16(363),
	6314: uint16(1),
	6315: uint16(anon_sym_DOT),
	6316: uint16(421),
	6317: uint16(1),
	6318: uint16(anon_sym_RPAREN),
	6319: uint16(353),
	6320: uint16(2),
	6321: uint16(anon_sym_LT),
	6322: uint16(anon_sym_GT),
	6323: uint16(355),
	6324: uint16(2),
	6325: uint16(anon_sym_EQ_EQ),
	6326: uint16(anon_sym_BANG_EQ),
	6327: uint16(351),
	6328: uint16(4),
	6329: uint16(anon_sym_PLUS),
	6330: uint16(anon_sym_DASH),
	6331: uint16(anon_sym_LT_EQ),
	6332: uint16(anon_sym_GT_EQ),
	6333: uint16(9),
	6334: uint16(3),
	6335: uint16(1),
	6336: uint16(sym_comment),
	6337: uint16(357),
	6338: uint16(1),
	6339: uint16(anon_sym_AMP_AMP),
	6340: uint16(359),
	6341: uint16(1),
	6342: uint16(anon_sym_PIPE_PIPE),
	6343: uint16(361),
	6344: uint16(1),
	6345: uint16(anon_sym_LBRACK),
	6346: uint16(363),
	6347: uint16(1),
	6348: uint16(anon_sym_DOT),
	6349: uint16(423),
	6350: uint16(1),
	6351: uint16(anon_sym_RBRACK),
	6352: uint16(353),
	6353: uint16(2),
	6354: uint16(anon_sym_LT),
	6355: uint16(anon_sym_GT),
	6356: uint16(355),
	6357: uint16(2),
	6358: uint16(anon_sym_EQ_EQ),
	6359: uint16(anon_sym_BANG_EQ),
	6360: uint16(351),
	6361: uint16(4),
	6362: uint16(anon_sym_PLUS),
	6363: uint16(anon_sym_DASH),
	6364: uint16(anon_sym_LT_EQ),
	6365: uint16(anon_sym_GT_EQ),
	6366: uint16(8),
	6367: uint16(3),
	6368: uint16(1),
	6369: uint16(sym_comment),
	6370: uint16(257),
	6371: uint16(1),
	6372: uint16(anon_sym_LBRACK),
	6373: uint16(259),
	6374: uint16(1),
	6375: uint16(anon_sym_DOT),
	6376: uint16(357),
	6377: uint16(1),
	6378: uint16(anon_sym_AMP_AMP),
	6379: uint16(359),
	6380: uint16(1),
	6381: uint16(anon_sym_PIPE_PIPE),
	6382: uint16(353),
	6383: uint16(2),
	6384: uint16(anon_sym_LT),
	6385: uint16(anon_sym_GT),
	6386: uint16(355),
	6387: uint16(2),
	6388: uint16(anon_sym_EQ_EQ),
	6389: uint16(anon_sym_BANG_EQ),
	6390: uint16(351),
	6391: uint16(4),
	6392: uint16(anon_sym_PLUS),
	6393: uint16(anon_sym_DASH),
	6394: uint16(anon_sym_LT_EQ),
	6395: uint16(anon_sym_GT_EQ),
	6396: uint16(8),
	6397: uint16(3),
	6398: uint16(1),
	6399: uint16(sym_comment),
	6400: uint16(219),
	6401: uint16(1),
	6402: uint16(anon_sym_LBRACK),
	6403: uint16(221),
	6404: uint16(1),
	6405: uint16(anon_sym_DOT),
	6406: uint16(357),
	6407: uint16(1),
	6408: uint16(anon_sym_AMP_AMP),
	6409: uint16(359),
	6410: uint16(1),
	6411: uint16(anon_sym_PIPE_PIPE),
	6412: uint16(353),
	6413: uint16(2),
	6414: uint16(anon_sym_LT),
	6415: uint16(anon_sym_GT),
	6416: uint16(355),
	6417: uint16(2),
	6418: uint16(anon_sym_EQ_EQ),
	6419: uint16(anon_sym_BANG_EQ),
	6420: uint16(351),
	6421: uint16(4),
	6422: uint16(anon_sym_PLUS),
	6423: uint16(anon_sym_DASH),
	6424: uint16(anon_sym_LT_EQ),
	6425: uint16(anon_sym_GT_EQ),
	6426: uint16(8),
	6427: uint16(3),
	6428: uint16(1),
	6429: uint16(sym_comment),
	6430: uint16(357),
	6431: uint16(1),
	6432: uint16(anon_sym_AMP_AMP),
	6433: uint16(359),
	6434: uint16(1),
	6435: uint16(anon_sym_PIPE_PIPE),
	6436: uint16(361),
	6437: uint16(1),
	6438: uint16(anon_sym_LBRACK),
	6439: uint16(363),
	6440: uint16(1),
	6441: uint16(anon_sym_DOT),
	6442: uint16(353),
	6443: uint16(2),
	6444: uint16(anon_sym_LT),
	6445: uint16(anon_sym_GT),
	6446: uint16(355),
	6447: uint16(2),
	6448: uint16(anon_sym_EQ_EQ),
	6449: uint16(anon_sym_BANG_EQ),
	6450: uint16(351),
	6451: uint16(4),
	6452: uint16(anon_sym_PLUS),
	6453: uint16(anon_sym_DASH),
	6454: uint16(anon_sym_LT_EQ),
	6455: uint16(anon_sym_GT_EQ),
	6456: uint16(7),
	6457: uint16(3),
	6458: uint16(1),
	6459: uint16(sym_comment),
	6460: uint16(425),
	6461: uint16(1),
	6462: uint16(anon_sym_DQUOTE),
	6463: uint16(429),
	6464: uint16(1),
	6465: uint16(anon_sym_DOLLAR),
	6466: uint16(431),
	6467: uint16(1),
	6468: uint16(anon_sym_DOLLAR_LBRACE),
	6469: uint16(215),
	6470: uint16(1),
	6471: uint16(sym_string_content),
	6472: uint16(427),
	6473: uint16(2),
	6474: uint16(sym__string_content),
	6475: uint16(sym_escape_sequence),
	6476: uint16(194),
	6477: uint16(2),
	6478: uint16(sym_expansion),
	6479: uint16(aux_sym_string_content_repeat1),
	6480: uint16(7),
	6481: uint16(3),
	6482: uint16(1),
	6483: uint16(sym_comment),
	6484: uint16(429),
	6485: uint16(1),
	6486: uint16(anon_sym_DOLLAR),
	6487: uint16(431),
	6488: uint16(1),
	6489: uint16(anon_sym_DOLLAR_LBRACE),
	6490: uint16(433),
	6491: uint16(1),
	6492: uint16(anon_sym_DQUOTE),
	6493: uint16(216),
	6494: uint16(1),
	6495: uint16(sym_string_content),
	6496: uint16(427),
	6497: uint16(2),
	6498: uint16(sym__string_content),
	6499: uint16(sym_escape_sequence),
	6500: uint16(194),
	6501: uint16(2),
	6502: uint16(sym_expansion),
	6503: uint16(aux_sym_string_content_repeat1),
	6504: uint16(7),
	6505: uint16(3),
	6506: uint16(1),
	6507: uint16(sym_comment),
	6508: uint16(429),
	6509: uint16(1),
	6510: uint16(anon_sym_DOLLAR),
	6511: uint16(431),
	6512: uint16(1),
	6513: uint16(anon_sym_DOLLAR_LBRACE),
	6514: uint16(435),
	6515: uint16(1),
	6516: uint16(anon_sym_DQUOTE),
	6517: uint16(219),
	6518: uint16(1),
	6519: uint16(sym_string_content),
	6520: uint16(427),
	6521: uint16(2),
	6522: uint16(sym__string_content),
	6523: uint16(sym_escape_sequence),
	6524: uint16(194),
	6525: uint16(2),
	6526: uint16(sym_expansion),
	6527: uint16(aux_sym_string_content_repeat1),
	6528: uint16(6),
	6529: uint16(3),
	6530: uint16(1),
	6531: uint16(sym_comment),
	6532: uint16(437),
	6533: uint16(1),
	6534: uint16(anon_sym_DQUOTE),
	6535: uint16(442),
	6536: uint16(1),
	6537: uint16(anon_sym_DOLLAR),
	6538: uint16(445),
	6539: uint16(1),
	6540: uint16(anon_sym_DOLLAR_LBRACE),
	6541: uint16(439),
	6542: uint16(2),
	6543: uint16(sym__string_content),
	6544: uint16(sym_escape_sequence),
	6545: uint16(193),
	6546: uint16(2),
	6547: uint16(sym_expansion),
	6548: uint16(aux_sym_string_content_repeat1),
	6549: uint16(6),
	6550: uint16(3),
	6551: uint16(1),
	6552: uint16(sym_comment),
	6553: uint16(429),
	6554: uint16(1),
	6555: uint16(anon_sym_DOLLAR),
	6556: uint16(431),
	6557: uint16(1),
	6558: uint16(anon_sym_DOLLAR_LBRACE),
	6559: uint16(448),
	6560: uint16(1),
	6561: uint16(anon_sym_DQUOTE),
	6562: uint16(450),
	6563: uint16(2),
	6564: uint16(sym__string_content),
	6565: uint16(sym_escape_sequence),
	6566: uint16(193),
	6567: uint16(2),
	6568: uint16(sym_expansion),
	6569: uint16(aux_sym_string_content_repeat1),
	6570: uint16(3),
	6571: uint16(3),
	6572: uint16(1),
	6573: uint16(sym_comment),
	6574: uint16(454),
	6575: uint16(1),
	6576: uint16(anon_sym_DOLLAR),
	6577: uint16(452),
	6578: uint16(4),
	6579: uint16(sym__string_content),
	6580: uint16(anon_sym_DQUOTE),
	6581: uint16(sym_escape_sequence),
	6582: uint16(anon_sym_DOLLAR_LBRACE),
	6583: uint16(3),
	6584: uint16(3),
	6585: uint16(1),
	6586: uint16(sym_comment),
	6587: uint16(458),
	6588: uint16(1),
	6589: uint16(anon_sym_DOLLAR),
	6590: uint16(456),
	6591: uint16(4),
	6592: uint16(sym__string_content),
	6593: uint16(anon_sym_DQUOTE),
	6594: uint16(sym_escape_sequence),
	6595: uint16(anon_sym_DOLLAR_LBRACE),
	6596: uint16(4),
	6597: uint16(3),
	6598: uint16(1),
	6599: uint16(sym_comment),
	6600: uint16(41),
	6601: uint16(1),
	6602: uint16(anon_sym_LBRACE),
	6603: uint16(460),
	6604: uint16(1),
	6605: uint16(anon_sym_if),
	6606: uint16(167),
	6607: uint16(2),
	6608: uint16(sym_if_statement),
	6609: uint16(sym_block),
	6610: uint16(4),
	6611: uint16(3),
	6612: uint16(1),
	6613: uint16(sym_comment),
	6614: uint16(17),
	6615: uint16(1),
	6616: uint16(anon_sym_LBRACE),
	6617: uint16(462),
	6618: uint16(1),
	6619: uint16(anon_sym_if),
	6620: uint16(165),
	6621: uint16(2),
	6622: uint16(sym_if_statement),
	6623: uint16(sym_block),
	6624: uint16(4),
	6625: uint16(3),
	6626: uint16(1),
	6627: uint16(sym_comment),
	6628: uint16(464),
	6629: uint16(1),
	6630: uint16(anon_sym_COMMA),
	6631: uint16(199),
	6632: uint16(1),
	6633: uint16(aux_sym_call_expression_repeat1),
	6634: uint16(369),
	6635: uint16(2),
	6636: uint16(anon_sym_RPAREN),
	6637: uint16(anon_sym_RBRACK),
	6638: uint16(4),
	6639: uint16(3),
	6640: uint16(1),
	6641: uint16(sym_comment),
	6642: uint16(275),
	6643: uint16(1),
	6644: uint16(anon_sym_RBRACK),
	6645: uint16(467),
	6646: uint16(1),
	6647: uint16(anon_sym_COMMA),
	6648: uint16(199),
	6649: uint16(1),
	6650: uint16(aux_sym_call_expression_repeat1),
	6651: uint16(4),
	6652: uint16(3),
	6653: uint16(1),
	6654: uint16(sym_comment),
	6655: uint16(289),
	6656: uint16(1),
	6657: uint16(anon_sym_RPAREN),
	6658: uint16(469),
	6659: uint16(1),
	6660: uint16(anon_sym_COMMA),
	6661: uint16(199),
	6662: uint16(1),
	6663: uint16(aux_sym_call_expression_repeat1),
	6664: uint16(4),
	6665: uint16(3),
	6666: uint16(1),
	6667: uint16(sym_comment),
	6668: uint16(291),
	6669: uint16(1),
	6670: uint16(anon_sym_RPAREN),
	6671: uint16(471),
	6672: uint16(1),
	6673: uint16(anon_sym_COMMA),
	6674: uint16(199),
	6675: uint16(1),
	6676: uint16(aux_sym_call_expression_repeat1),
	6677: uint16(4),
	6678: uint16(3),
	6679: uint16(1),
	6680: uint16(sym_comment),
	6681: uint16(295),
	6682: uint16(1),
	6683: uint16(anon_sym_RBRACK),
	6684: uint16(473),
	6685: uint16(1),
	6686: uint16(anon_sym_COMMA),
	6687: uint16(199),
	6688: uint16(1),
	6689: uint16(aux_sym_call_expression_repeat1),
	6690: uint16(4),
	6691: uint16(3),
	6692: uint16(1),
	6693: uint16(sym_comment),
	6694: uint16(305),
	6695: uint16(1),
	6696: uint16(anon_sym_RPAREN),
	6697: uint16(475),
	6698: uint16(1),
	6699: uint16(anon_sym_COMMA),
	6700: uint16(199),
	6701: uint16(1),
	6702: uint16(aux_sym_call_expression_repeat1),
	6703: uint16(4),
	6704: uint16(3),
	6705: uint16(1),
	6706: uint16(sym_comment),
	6707: uint16(307),
	6708: uint16(1),
	6709: uint16(anon_sym_RBRACK),
	6710: uint16(477),
	6711: uint16(1),
	6712: uint16(anon_sym_COMMA),
	6713: uint16(199),
	6714: uint16(1),
	6715: uint16(aux_sym_call_expression_repeat1),
	6716: uint16(3),
	6717: uint16(3),
	6718: uint16(1),
	6719: uint16(sym_comment),
	6720: uint16(17),
	6721: uint16(1),
	6722: uint16(anon_sym_LBRACE),
	6723: uint16(131),
	6724: uint16(1),
	6725: uint16(sym_block),
	6726: uint16(3),
	6727: uint16(3),
	6728: uint16(1),
	6729: uint16(sym_comment),
	6730: uint16(41),
	6731: uint16(1),
	6732: uint16(anon_sym_LBRACE),
	6733: uint16(183),
	6734: uint16(1),
	6735: uint16(sym_block),
	6736: uint16(3),
	6737: uint16(3),
	6738: uint16(1),
	6739: uint16(sym_comment),
	6740: uint16(41),
	6741: uint16(1),
	6742: uint16(anon_sym_LBRACE),
	6743: uint16(130),
	6744: uint16(1),
	6745: uint16(sym_block),
	6746: uint16(2),
	6747: uint16(3),
	6748: uint16(1),
	6749: uint16(sym_comment),
	6750: uint16(479),
	6751: uint16(2),
	6752: uint16(sym_hex),
	6753: uint16(sym_identifier),
	6754: uint16(3),
	6755: uint16(3),
	6756: uint16(1),
	6757: uint16(sym_comment),
	6758: uint16(17),
	6759: uint16(1),
	6760: uint16(anon_sym_LBRACE),
	6761: uint16(180),
	6762: uint16(1),
	6763: uint16(sym_block),
	6764: uint16(2),
	6765: uint16(3),
	6766: uint16(1),
	6767: uint16(sym_comment),
	6768: uint16(481),
	6769: uint16(1),
	6770: uint16(anon_sym_LPAREN),
	6771: uint16(2),
	6772: uint16(3),
	6773: uint16(1),
	6774: uint16(sym_comment),
	6775: uint16(483),
	6776: uint16(1),
	6777: uint16(sym_identifier),
	6778: uint16(2),
	6779: uint16(3),
	6780: uint16(1),
	6781: uint16(sym_comment),
	6782: uint16(485),
	6783: uint16(1),
	6784: uint16(sym_identifier),
	6785: uint16(2),
	6786: uint16(3),
	6787: uint16(1),
	6788: uint16(sym_comment),
	6789: uint16(487),
	6790: uint16(1),
	6791: uint16(anon_sym_COMMA),
	6792: uint16(2),
	6793: uint16(3),
	6794: uint16(1),
	6795: uint16(sym_comment),
	6796: uint16(489),
	6797: uint16(1),
	6798: uint16(anon_sym_DQUOTE),
	6799: uint16(2),
	6800: uint16(3),
	6801: uint16(1),
	6802: uint16(sym_comment),
	6803: uint16(491),
	6804: uint16(1),
	6805: uint16(anon_sym_DQUOTE),
	6806: uint16(2),
	6807: uint16(3),
	6808: uint16(1),
	6809: uint16(sym_comment),
	6810: uint16(493),
	6811: uint16(1),
	6812: uint16(sym_identifier),
	6813: uint16(2),
	6814: uint16(3),
	6815: uint16(1),
	6816: uint16(sym_comment),
	6817: uint16(495),
	6818: uint16(1),
	6820: uint16(2),
	6821: uint16(3),
	6822: uint16(1),
	6823: uint16(sym_comment),
	6824: uint16(497),
	6825: uint16(1),
	6826: uint16(anon_sym_DQUOTE),
	6827: uint16(2),
	6828: uint16(3),
	6829: uint16(1),
	6830: uint16(sym_comment),
	6831: uint16(499),
	6832: uint16(1),
	6833: uint16(sym_identifier),
	6834: uint16(2),
	6835: uint16(3),
	6836: uint16(1),
	6837: uint16(sym_comment),
	6838: uint16(501),
	6839: uint16(1),
	6840: uint16(anon_sym_LPAREN),
	6841: uint16(2),
	6842: uint16(3),
	6843: uint16(1),
	6844: uint16(sym_comment),
	6845: uint16(503),
	6846: uint16(1),
	6847: uint16(anon_sym_LPAREN),
	6848: uint16(2),
	6849: uint16(3),
	6850: uint16(1),
	6851: uint16(sym_comment),
	6852: uint16(505),
	6853: uint16(1),
	6854: uint16(anon_sym_LPAREN),
	6855: uint16(2),
	6856: uint16(3),
	6857: uint16(1),
	6858: uint16(sym_comment),
	6859: uint16(507),
	6860: uint16(1),
	6861: uint16(anon_sym_LPAREN),
	6862: uint16(2),
	6863: uint16(3),
	6864: uint16(1),
	6865: uint16(sym_comment),
	6866: uint16(509),
	6867: uint16(1),
	6868: uint16(anon_sym_COMMA),
	6869: uint16(2),
	6870: uint16(3),
	6871: uint16(1),
	6872: uint16(sym_comment),
	6873: uint16(511),
	6874: uint16(1),
	6875: uint16(sym_identifier),
	6876: uint16(2),
	6877: uint16(3),
	6878: uint16(1),
	6879: uint16(sym_comment),
	6880: uint16(513),
	6881: uint16(1),
	6882: uint16(anon_sym_LPAREN),
}

var ts_small_parse_table_map = [217]uint32_t{
	1:   uint32(35),
	2:   uint32(76),
	3:   uint32(111),
	4:   uint32(146),
	5:   uint32(185),
	6:   uint32(220),
	7:   uint32(261),
	8:   uint32(300),
	9:   uint32(335),
	10:  uint32(370),
	11:  uint32(403),
	12:  uint32(438),
	13:  uint32(473),
	14:  uint32(506),
	15:  uint32(541),
	16:  uint32(576),
	17:  uint32(609),
	18:  uint32(644),
	19:  uint32(679),
	20:  uint32(712),
	21:  uint32(746),
	22:  uint32(778),
	23:  uint32(810),
	24:  uint32(842),
	25:  uint32(874),
	26:  uint32(906),
	27:  uint32(938),
	28:  uint32(970),
	29:  uint32(1002),
	30:  uint32(1036),
	31:  uint32(1068),
	32:  uint32(1100),
	33:  uint32(1132),
	34:  uint32(1178),
	35:  uint32(1210),
	36:  uint32(1246),
	37:  uint32(1286),
	38:  uint32(1318),
	39:  uint32(1360),
	40:  uint32(1406),
	41:  uint32(1450),
	42:  uint32(1482),
	43:  uint32(1514),
	44:  uint32(1546),
	45:  uint32(1578),
	46:  uint32(1610),
	47:  uint32(1642),
	48:  uint32(1674),
	49:  uint32(1706),
	50:  uint32(1738),
	51:  uint32(1784),
	52:  uint32(1820),
	53:  uint32(1860),
	54:  uint32(1902),
	55:  uint32(1946),
	56:  uint32(1978),
	57:  uint32(2024),
	58:  uint32(2056),
	59:  uint32(2088),
	60:  uint32(2120),
	61:  uint32(2152),
	62:  uint32(2184),
	63:  uint32(2216),
	64:  uint32(2248),
	65:  uint32(2298),
	66:  uint32(2348),
	67:  uint32(2398),
	68:  uint32(2448),
	69:  uint32(2498),
	70:  uint32(2548),
	71:  uint32(2598),
	72:  uint32(2648),
	73:  uint32(2698),
	74:  uint32(2748),
	75:  uint32(2798),
	76:  uint32(2848),
	77:  uint32(2898),
	78:  uint32(2948),
	79:  uint32(2998),
	80:  uint32(3048),
	81:  uint32(3098),
	82:  uint32(3148),
	83:  uint32(3195),
	84:  uint32(3242),
	85:  uint32(3289),
	86:  uint32(3336),
	87:  uint32(3383),
	88:  uint32(3430),
	89:  uint32(3477),
	90:  uint32(3524),
	91:  uint32(3573),
	92:  uint32(3620),
	93:  uint32(3667),
	94:  uint32(3714),
	95:  uint32(3763),
	96:  uint32(3810),
	97:  uint32(3857),
	98:  uint32(3904),
	99:  uint32(3951),
	100: uint32(3998),
	101: uint32(4045),
	102: uint32(4092),
	103: uint32(4139),
	104: uint32(4188),
	105: uint32(4235),
	106: uint32(4282),
	107: uint32(4329),
	108: uint32(4376),
	109: uint32(4423),
	110: uint32(4472),
	111: uint32(4519),
	112: uint32(4566),
	113: uint32(4613),
	114: uint32(4642),
	115: uint32(4671),
	116: uint32(4700),
	117: uint32(4729),
	118: uint32(4757),
	119: uint32(4785),
	120: uint32(4813),
	121: uint32(4841),
	122: uint32(4865),
	123: uint32(4889),
	124: uint32(4917),
	125: uint32(4943),
	126: uint32(4971),
	127: uint32(5010),
	128: uint32(5041),
	129: uint32(5064),
	130: uint32(5087),
	131: uint32(5126),
	132: uint32(5149),
	133: uint32(5172),
	134: uint32(5195),
	135: uint32(5218),
	136: uint32(5241),
	137: uint32(5264),
	138: uint32(5287),
	139: uint32(5314),
	140: uint32(5343),
	141: uint32(5366),
	142: uint32(5401),
	143: uint32(5440),
	144: uint32(5473),
	145: uint32(5512),
	146: uint32(5535),
	147: uint32(5558),
	148: uint32(5581),
	149: uint32(5604),
	150: uint32(5627),
	151: uint32(5666),
	152: uint32(5689),
	153: uint32(5712),
	154: uint32(5751),
	155: uint32(5773),
	156: uint32(5799),
	157: uint32(5821),
	158: uint32(5844),
	159: uint32(5877),
	160: uint32(5910),
	161: uint32(5943),
	162: uint32(5964),
	163: uint32(5997),
	164: uint32(6018),
	165: uint32(6051),
	166: uint32(6084),
	167: uint32(6117),
	168: uint32(6138),
	169: uint32(6159),
	170: uint32(6180),
	171: uint32(6213),
	172: uint32(6246),
	173: uint32(6267),
	174: uint32(6300),
	175: uint32(6333),
	176: uint32(6366),
	177: uint32(6396),
	178: uint32(6426),
	179: uint32(6456),
	180: uint32(6480),
	181: uint32(6504),
	182: uint32(6528),
	183: uint32(6549),
	184: uint32(6570),
	185: uint32(6583),
	186: uint32(6596),
	187: uint32(6610),
	188: uint32(6624),
	189: uint32(6638),
	190: uint32(6651),
	191: uint32(6664),
	192: uint32(6677),
	193: uint32(6690),
	194: uint32(6703),
	195: uint32(6716),
	196: uint32(6726),
	197: uint32(6736),
	198: uint32(6746),
	199: uint32(6754),
	200: uint32(6764),
	201: uint32(6771),
	202: uint32(6778),
	203: uint32(6785),
	204: uint32(6792),
	205: uint32(6799),
	206: uint32(6806),
	207: uint32(6813),
	208: uint32(6820),
	209: uint32(6827),
	210: uint32(6834),
	211: uint32(6841),
	212: uint32(6848),
	213: uint32(6855),
	214: uint32(6862),
	215: uint32(6869),
	216: uint32(6876),
}

var ts_parse_actions = [515]TSParseActionEntry{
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
		Fextra: libc.BoolUint8(true1 != 0),
	}})))),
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
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	6: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token: uint8(TSParseActionTypeReduce),
		Fsymbol:     uint16(sym_source_file),
	})))),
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
		Fstate: uint16(libc.Int32FromInt32(12)),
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
		Fcount: uint8(1),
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
		Fstate: uint16(libc.Int32FromInt32(211)),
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
		Fstate: uint16(libc.Int32FromInt32(95)),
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
		Fcount: uint8(1),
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
		Fstate: uint16(libc.Int32FromInt32(223)),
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
		Fcount: uint8(1),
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
		Fstate: uint16(libc.Int32FromInt32(222)),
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
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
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
		Fstate: uint16(libc.Int32FromInt32(6)),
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
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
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
		Fstate: uint16(libc.Int32FromInt32(105)),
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
		Fstate: uint16(libc.Int32FromInt32(76)),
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
		Fstate: uint16(libc.Int32FromInt32(191)),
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
		Fstate: uint16(libc.Int32FromInt32(53)),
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
		Fcount: uint8(1),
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
		Fstate: uint16(libc.Int32FromInt32(58)),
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
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_source_file),
	})))),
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
		Fcount: uint8(1),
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
		Fstate: uint16(libc.Int32FromInt32(17)),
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
		Fcount: uint8(1),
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
		Fstate: uint16(libc.Int32FromInt32(221)),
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
		Fstate: uint16(libc.Int32FromInt32(100)),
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
		Fcount: uint8(1),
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
		Fstate: uint16(libc.Int32FromInt32(224)),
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
		Fcount: uint8(1),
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
		Fstate: uint16(libc.Int32FromInt32(227)),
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
		Fstate: uint16(libc.Int32FromInt32(3)),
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
		Fstate: uint16(libc.Int32FromInt32(30)),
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
		Fstate: uint16(libc.Int32FromInt32(101)),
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
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	48: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(90)),
	}})))),
	49: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	50: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(192)),
	}})))),
	51: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(43)),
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
		Fcount: uint8(1),
	}})),
	54: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(42)),
	}})))),
	55: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	56: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
	57: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(17)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	58: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	59: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
	60: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(221)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	61: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	62: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
	63: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(100)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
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
		Fcount: uint8(2),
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
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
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
		Fstate:      uint16(libc.Int32FromInt32(224)),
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
		Fcount: uint8(2),
	}})),
	68: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
	69: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(227)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	70: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	71: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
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
		Fstate:      uint16(libc.Int32FromInt32(3)),
		Frepetition: libc.BoolUint8(true1 != 0),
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
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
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
		Fcount:    uint8(2),
		Freusable: libc.BoolUint8(true1 != 0),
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
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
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
		Fstate:      uint16(libc.Int32FromInt32(101)),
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
		Fcount:    uint8(2),
		Freusable: libc.BoolUint8(true1 != 0),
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
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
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
		Fstate:      uint16(libc.Int32FromInt32(90)),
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
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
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
		Fstate:      uint16(libc.Int32FromInt32(192)),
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
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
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
		Fstate:      uint16(libc.Int32FromInt32(43)),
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
		Fcount: uint8(2),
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
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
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
		Fstate:      uint16(libc.Int32FromInt32(42)),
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
		Fcount:    uint8(1),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	91: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(146)),
	}})))),
	92: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	93: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(27)),
	}})))),
	94: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	95: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
	96: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(12)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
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
		Fcount: uint8(2),
	}})),
	98: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
	99: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(211)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	100: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	101: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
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
		Fstate:      uint16(libc.Int32FromInt32(95)),
		Frepetition: libc.BoolUint8(true1 != 0),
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
		Fcount: uint8(2),
	}})),
	104: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
	105: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(223)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	106: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	107: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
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
		Fstate:      uint16(libc.Int32FromInt32(222)),
		Frepetition: libc.BoolUint8(true1 != 0),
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
		Fcount:    uint8(2),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	110: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
	111: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(6)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	112: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	113: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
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
		Fstate:      uint16(libc.Int32FromInt32(105)),
		Frepetition: libc.BoolUint8(true1 != 0),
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
		Fcount:    uint8(2),
		Freusable: libc.BoolUint8(true1 != 0),
	}})),
	116: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
	117: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(76)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	118: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	119: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
	120: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(191)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	121: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	122: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
	123: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(53)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	124: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	125: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_source_file_repeat1),
	})))),
	126: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(58)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	127: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	128: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(24)),
	}})))),
	129: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	130: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(21)),
	}})))),
	131: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	132: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(159)),
	}})))),
	133: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	134: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(3),
		Fsymbol:        uint16(sym_scope_access),
		Fproduction_id: uint16(3),
	})))),
	135: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	136: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(3),
		Fsymbol:        uint16(sym_scope_access),
		Fproduction_id: uint16(3),
	})))),
	137: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	138: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_primary_expression),
	})))),
	139: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	140: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_primary_expression),
	})))),
	141: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	142: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(84)),
	}})))),
	143: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	144: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(123)),
	}})))),
	145: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	146: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(123)),
	}})))),
	147: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	148: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(4),
		Fsymbol:        uint16(sym_array_access),
		Fproduction_id: uint16(4),
	})))),
	149: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	150: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(4),
		Fsymbol:        uint16(sym_array_access),
		Fproduction_id: uint16(4),
	})))),
	151: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	152: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(83)),
	}})))),
	153: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	154: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(107)),
	}})))),
	155: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	156: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(107)),
	}})))),
	157: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	158: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(5),
		Fsymbol:        uint16(sym_call_expression),
		Fproduction_id: uint16(1),
	})))),
	159: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	160: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(5),
		Fsymbol:        uint16(sym_call_expression),
		Fproduction_id: uint16(1),
	})))),
	161: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	162: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
	163: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	164: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
	165: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	166: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(4),
		Fsymbol:        uint16(sym_call_expression),
		Fproduction_id: uint16(1),
	})))),
	167: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	168: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(4),
		Fsymbol:        uint16(sym_call_expression),
		Fproduction_id: uint16(1),
	})))),
	169: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	170: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(6),
		Fsymbol:        uint16(sym_call_expression),
		Fproduction_id: uint16(1),
	})))),
	171: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	172: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(6),
		Fsymbol:        uint16(sym_call_expression),
		Fproduction_id: uint16(1),
	})))),
	173: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	174: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
	175: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	176: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
	177: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	178: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(3),
		Fsymbol:        uint16(sym_call_expression),
		Fproduction_id: uint16(1),
	})))),
	179: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	180: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(3),
		Fsymbol:        uint16(sym_call_expression),
		Fproduction_id: uint16(1),
	})))),
	181: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	182: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_parenthesized_expression),
	})))),
	183: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	184: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_parenthesized_expression),
	})))),
	185: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	186: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(sym_string),
	})))),
	187: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	188: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(sym_string),
	})))),
	189: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	190: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(sym_list),
	})))),
	191: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	192: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(sym_list),
	})))),
	193: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	194: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(sym_unary_expression),
	})))),
	195: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	196: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(sym_unary_expression),
	})))),
	197: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	198: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_expression),
	})))),
	199: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	200: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_expression),
	})))),
	201: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	202: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_boolean),
	})))),
	203: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	204: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_boolean),
	})))),
	205: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	206: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_assignment_statement),
	})))),
	207: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	208: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_assignment_statement),
	})))),
	209: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	210: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(116)),
	}})))),
	211: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	212: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(116)),
	}})))),
	213: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	214: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(115)),
	}})))),
	215: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	216: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(113)),
	}})))),
	217: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	218: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(98)),
	}})))),
	219: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	220: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(112)),
	}})))),
	221: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	222: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(217)),
	}})))),
	223: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	224: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_string),
	})))),
	225: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	226: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_string),
	})))),
	227: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	228: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(3),
		Fsymbol:        uint16(sym_binary_expression),
		Fproduction_id: uint16(2),
	})))),
	229: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	230: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(3),
		Fsymbol:        uint16(sym_binary_expression),
		Fproduction_id: uint16(2),
	})))),
	231: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	232: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_list),
	})))),
	233: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	234: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_list),
	})))),
	235: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	236: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_statement),
	})))),
	237: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	238: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_statement),
	})))),
	239: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	240: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_list),
	})))),
	241: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	242: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_list),
	})))),
	243: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	244: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(7),
		Fsymbol:        uint16(sym_call_expression),
		Fproduction_id: uint16(1),
	})))),
	245: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	246: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(7),
		Fsymbol:        uint16(sym_call_expression),
		Fproduction_id: uint16(1),
	})))),
	247: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	248: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(94)),
	}})))),
	249: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	250: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(94)),
	}})))),
	251: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	252: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(93)),
	}})))),
	253: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	254: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(104)),
	}})))),
	255: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	256: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(103)),
	}})))),
	257: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	258: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(102)),
	}})))),
	259: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	260: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(213)),
	}})))),
	261: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	262: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(5),
		Fsymbol:      uint16(sym_list),
	})))),
	263: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	264: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(5),
		Fsymbol:      uint16(sym_list),
	})))),
	265: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	266: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(135)),
	}})))),
	267: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	268: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(99)),
	}})))),
	269: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	270: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(10)),
	}})))),
	271: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	272: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(114)),
	}})))),
	273: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	274: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(89)),
	}})))),
	275: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	276: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(142)),
	}})))),
	277: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	278: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(190)),
	}})))),
	279: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	280: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(163)),
	}})))),
	281: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	282: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(162)),
	}})))),
	283: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	284: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(37)),
	}})))),
	285: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	286: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(71)),
	}})))),
	287: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	288: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(23)),
	}})))),
	289: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	290: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(20)),
	}})))),
	291: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	292: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(19)),
	}})))),
	293: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	294: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(66)),
	}})))),
	295: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	296: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(54)),
	}})))),
	297: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	298: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(29)),
	}})))),
	299: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	300: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(28)),
	}})))),
	301: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	302: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(25)),
	}})))),
	303: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	304: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(147)),
	}})))),
	305: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	306: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(125)),
	}})))),
	307: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	308: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(69)),
	}})))),
	309: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	310: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(157)),
	}})))),
	311: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	312: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(35)),
	}})))),
	313: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	314: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(127)),
	}})))),
	315: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	316: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(124)),
	}})))),
	317: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	318: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(31)),
	}})))),
	319: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	320: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(40)),
	}})))),
	321: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	322: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(166)),
	}})))),
	323: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	324: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_if_statement_repeat1),
	})))),
	325: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	326: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_if_statement_repeat1),
	})))),
	327: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	328: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_if_statement_repeat1),
	})))),
	329: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(197)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	330: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	331: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(6),
		Fsymbol:        uint16(sym_if_statement),
		Fproduction_id: uint16(5),
	})))),
	332: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	333: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(6),
		Fsymbol:        uint16(sym_if_statement),
		Fproduction_id: uint16(5),
	})))),
	334: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(197)),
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
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(5),
		Fsymbol:        uint16(sym_if_statement),
		Fproduction_id: uint16(5),
	})))),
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
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(5),
		Fsymbol:        uint16(sym_if_statement),
		Fproduction_id: uint16(5),
	})))),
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
		Fstate: uint16(libc.Int32FromInt32(198)),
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
		Fcount: uint8(2),
	}})),
	343: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_if_statement_repeat1),
	})))),
	344: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(198)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	345: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	346: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(91)),
	}})))),
	347: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	348: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(22)),
	}})))),
	349: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	350: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(80)),
	}})))),
	351: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	352: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(108)),
	}})))),
	353: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	354: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(108)),
	}})))),
	355: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	356: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(109)),
	}})))),
	357: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	358: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(110)),
	}})))),
	359: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	360: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(111)),
	}})))),
	361: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	362: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(97)),
	}})))),
	363: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	364: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(220)),
	}})))),
	365: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	366: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(88)),
	}})))),
	367: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	368: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(55)),
	}})))),
	369: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	370: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_call_expression_repeat1),
	})))),
	371: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	372: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(75)),
	}})))),
	373: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	374: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(140)),
	}})))),
	375: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	376: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(26)),
	}})))),
	377: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	378: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(79)),
	}})))),
	379: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	380: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(82)),
	}})))),
	381: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	382: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(48)),
	}})))),
	383: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	384: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(126)),
	}})))),
	385: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	386: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(87)),
	}})))),
	387: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	388: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(2),
		Fsymbol:        uint16(sym_else_statement),
		Fproduction_id: uint16(6),
	})))),
	389: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	390: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(2),
		Fsymbol:        uint16(sym_else_statement),
		Fproduction_id: uint16(6),
	})))),
	391: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	392: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(196)),
	}})))),
	393: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	394: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(33)),
	}})))),
	395: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	396: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(207)),
	}})))),
	397: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	398: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(208)),
	}})))),
	399: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	400: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(52)),
	}})))),
	401: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	402: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_import_statement),
	})))),
	403: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	404: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(4),
		Fsymbol:      uint16(sym_import_statement),
	})))),
	405: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	406: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(13)),
	}})))),
	407: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	408: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(145)),
	}})))),
	409: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	410: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(14)),
	}})))),
	411: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	412: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(7),
		Fsymbol:        uint16(sym_foreach_statement),
		Fproduction_id: uint16(7),
	})))),
	413: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	414: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:    uint8(TSParseActionTypeReduce),
		Fchild_count:   uint8(7),
		Fsymbol:        uint16(sym_foreach_statement),
		Fproduction_id: uint16(7),
	})))),
	415: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	416: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(210)),
	}})))),
	417: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	418: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(178)),
	}})))),
	419: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	420: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(174)),
	}})))),
	421: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	422: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(206)),
	}})))),
	423: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	424: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(132)),
	}})))),
	425: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	426: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(156)),
	}})))),
	427: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	428: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(194)),
	}})))),
	429: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	430: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(209)),
	}})))),
	431: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	432: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(120)),
	}})))),
	433: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	434: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(39)),
	}})))),
	435: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	436: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(34)),
	}})))),
	437: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	438: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_string_content_repeat1),
	})))),
	439: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	440: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_string_content_repeat1),
	})))),
	441: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(193)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	442: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	443: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_string_content_repeat1),
	})))),
	444: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(209)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	445: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	446: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_string_content_repeat1),
	})))),
	447: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(120)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	448: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	449: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(1),
		Fsymbol:      uint16(sym_string_content),
	})))),
	450: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	451: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(193)),
	}})))),
	452: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	453: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(sym_expansion),
	})))),
	454: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	455: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(sym_expansion),
	})))),
	456: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	457: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_expansion),
	})))),
	458: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	459: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(3),
		Fsymbol:      uint16(sym_expansion),
	})))),
	460: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	461: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(224)),
	}})))),
	462: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	463: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(223)),
	}})))),
	464: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	465: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
		Ftype_token         uint8_t
		Fchild_count        uint8_t
		Fsymbol             TSSymbol
		Fdynamic_precedence int16_t
		Fproduction_id      uint16_t
	}{
		Ftype_token:  uint8(TSParseActionTypeReduce),
		Fchild_count: uint8(2),
		Fsymbol:      uint16(aux_sym_call_expression_repeat1),
	})))),
	466: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate:      uint16(libc.Int32FromInt32(118)),
		Frepetition: libc.BoolUint8(true1 != 0),
	}})))),
	467: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	468: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(86)),
	}})))),
	469: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	470: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(78)),
	}})))),
	471: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	472: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(85)),
	}})))),
	473: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	474: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(81)),
	}})))),
	475: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	476: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(92)),
	}})))),
	477: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	478: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(77)),
	}})))),
	479: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	480: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(195)),
	}})))),
	481: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	482: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(117)),
	}})))),
	483: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	484: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(214)),
	}})))),
	485: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	486: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(11)),
	}})))),
	487: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	488: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(106)),
	}})))),
	489: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	490: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(144)),
	}})))),
	491: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	492: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(60)),
	}})))),
	493: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	494: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(16)),
	}})))),
	495: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	496: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
		f uint8_t
		_ [7]byte
	}{f: uint8(TSParseActionTypeAccept)})),
	497: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	498: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(45)),
	}})))),
	499: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	500: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(133)),
	}})))),
	501: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	502: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(96)),
	}})))),
	503: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	504: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(212)),
	}})))),
	505: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	506: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(121)),
	}})))),
	507: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	508: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(119)),
	}})))),
	509: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	510: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(122)),
	}})))),
	511: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	512: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(225)),
	}})))),
	513: *(*TSParseActionEntry)(unsafe.Pointer(&struct {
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
	514: *(*TSParseActionEntry)(unsafe.Pointer(&*(*TSParseAction)(unsafe.Pointer(&struct {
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
		Fstate: uint16(libc.Int32FromInt32(226)),
	}})))),
}

type ts_external_scanner_symbol_identifiers = int32

const ts_external_token__string_content = 0

var ts_external_scanner_symbol_map = [1]TSSymbol{
	0: uint16(sym__string_content),
}

var ts_external_scanner_states = [2][1]uint8{
	1: {
		0: libc.BoolUint8(true1 != 0),
	},
}

func tree_sitter_gn(tls *libc.TLS) (r uintptr) {
	return uintptr(unsafe.Pointer(&language))
}

var language = TSLanguage{
	Fversion:                   uint32(LANGUAGE_VERSION),
	Fsymbol_count:              uint32(SYMBOL_COUNT),
	Ftoken_count:               uint32(TOKEN_COUNT),
	Fexternal_token_count:      uint32(EXTERNAL_TOKEN_COUNT),
	Fstate_count:               uint32(STATE_COUNT),
	Flarge_state_count:         uint32(LARGE_STATE_COUNT),
	Fproduction_id_count:       uint32(PRODUCTION_ID_COUNT),
	Ffield_count:               uint32(FIELD_COUNT),
	Fmax_alias_sequence_length: uint16(MAX_ALIAS_SEQUENCE_LENGTH),
	Fparse_table:               uintptr(unsafe.Pointer(&ts_parse_table)),
	Fsmall_parse_table:         uintptr(unsafe.Pointer(&ts_small_parse_table)),
	Fsmall_parse_table_map:     uintptr(unsafe.Pointer(&ts_small_parse_table_map)),
	Fparse_actions:             uintptr(unsafe.Pointer(&ts_parse_actions)),
	Fsymbol_names:              uintptr(unsafe.Pointer(&ts_symbol_names)),
	Ffield_names:               uintptr(unsafe.Pointer(&ts_field_names)),
	Ffield_map_slices:          uintptr(unsafe.Pointer(&ts_field_map_slices)),
	Ffield_map_entries:         uintptr(unsafe.Pointer(&ts_field_map_entries)),
	Fsymbol_metadata:           uintptr(unsafe.Pointer(&ts_symbol_metadata)),
	Fpublic_symbol_map:         uintptr(unsafe.Pointer(&ts_symbol_map)),
	Falias_map:                 uintptr(unsafe.Pointer(&ts_non_terminal_alias_map)),
	Falias_sequences:           uintptr(unsafe.Pointer(&ts_alias_sequences)),
	Flex_modes:                 uintptr(unsafe.Pointer(&ts_lex_modes)),
	Fkeyword_capture_token:     uint16(sym_identifier),
	Fexternal_scanner: struct {
		Fstates      uintptr
		Fsymbol_map  uintptr
		Fcreate      uintptr
		Fdestroy     uintptr
		Fscan        uintptr
		Fserialize   uintptr
		Fdeserialize uintptr
	}{
		Fstates:     uintptr(unsafe.Pointer(&ts_external_scanner_states)),
		Fsymbol_map: uintptr(unsafe.Pointer(&ts_external_scanner_symbol_map)),
	},
	Fprimary_state_ids: uintptr(unsafe.Pointer(&ts_primary_state_ids)),
}

func init() {
	p := unsafe.Pointer(&language)
	*(*uintptr)(unsafe.Add(p, 144)) = __ccgo_fp(ts_lex)
	*(*uintptr)(unsafe.Add(p, 152)) = __ccgo_fp(ts_lex_keywords)
	*(*uintptr)(unsafe.Add(p, 184)) = __ccgo_fp(tree_sitter_gn_external_scanner_create)
	*(*uintptr)(unsafe.Add(p, 192)) = __ccgo_fp(tree_sitter_gn_external_scanner_destroy)
	*(*uintptr)(unsafe.Add(p, 200)) = __ccgo_fp(tree_sitter_gn_external_scanner_scan)
	*(*uintptr)(unsafe.Add(p, 208)) = __ccgo_fp(tree_sitter_gn_external_scanner_serialize)
	*(*uintptr)(unsafe.Add(p, 216)) = __ccgo_fp(tree_sitter_gn_external_scanner_deserialize)
}

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

var __ccgo_ts = (*reflect.StringHeader)(unsafe.Pointer(&__ccgo_ts1)).Data

var __ccgo_ts1 = "end\x00identifier\x00import\x00(\x00)\x00if\x00else\x00foreach\x00,\x00{\x00}\x00=\x00+=\x00-=\x00!\x00+\x00-\x00<\x00<=\x00>\x00>=\x00==\x00!=\x00&&\x00||\x00[\x00]\x00.\x00\"\x00escape_sequence\x00$\x00${\x00integer\x00hex\x00true\x00false\x00comment\x00_string_content\x00source_file\x00statement\x00import_statement\x00if_statement\x00else_statement\x00foreach_statement\x00block\x00assignment_statement\x00expression\x00primary_expression\x00unary_expression\x00binary_expression\x00call_expression\x00array_access\x00scope_access\x00parenthesized_expression\x00list\x00string\x00string_content\x00expansion\x00boolean\x00source_file_repeat1\x00if_statement_repeat1\x00call_expression_repeat1\x00string_content_repeat1\x00alternative\x00array\x00condition\x00consequence\x00field\x00function\x00index\x00item\x00left\x00operator\x00right\x00scope\x00"
