package dynalloc

// SVC 99 verb codes (S99VERB).
type Verb uint8

const (
	VerbAlloc         Verb = 0x01 // dsname or pathname allocation
	VerbUnalloc       Verb = 0x02 // dynamic unallocation
	VerbConcat        Verb = 0x03 // dynamic concatenation
	VerbDeconcat      Verb = 0x04 // dynamic deconcatenation
	VerbRemoveInUse   Verb = 0x05 // remove in-use based on task ID
	VerbDDNameAlloc   Verb = 0x06 // ddname allocation
	VerbInfoRetrieval Verb = 0x07 // dynamic information retrieval
)

// Request block flag bits (S99FLAG1).
const (
	FlagONCNV uint16 = 0x8000 // S99ONCNV: only use convertible existing allocation
	FlagNOCNV uint16 = 0x4000 // S99NOCNV: do not use an existing allocation
	FlagNOMNT uint16 = 0x2000 // S99NOMNT: do not mount or consider offline units
	FlagJBSYS uint16 = 0x1000 // S99JBSYS: job-related SYSOUT
	FlagCNENQ uint16 = 0x0800 // S99CNENQ: conditional ENQ on TIOT
	FlagGDGNT uint16 = 0x0400 // S99GDGNT: locate GDG relative generation
	FlagMSGL0 uint16 = 0x0200 // S99MSGL0: suppress allocation messages
	FlagNOMIG uint16 = 0x0100 // S99NOMIG: do not recall migrated data sets
	FlagNOSYM uint16 = 0x0080 // S99NOSYM: no symbolic substitution
	FlagACUCB uint16 = 0x0040 // S99ACUCB: use actual UCB addresses
	FlagDSABA uint16 = 0x0020 // S99DSABA: DSAB above 16M
	FlagDXACU uint16 = 0x0010 // S99DXACU: above-the-line DSAB/XTIOT/UCBs
)

// Text unit keys for verb 01 (dsname or pathname allocation).
const (
	DALDDNAM           uint16 = 0x0001 // ddname
	DALDSNAM           uint16 = 0x0002 // data set name
	DALMEMBR           uint16 = 0x0003 // member name or relative generation
	DALSTATS           uint16 = 0x0004 // data set status
	DALNDISP           uint16 = 0x0005 // normal disposition
	DALCDISP           uint16 = 0x0006 // conditional disposition
	DALTRK             uint16 = 0x0007 // space in tracks
	DALCYL             uint16 = 0x0008 // space in cylinders
	DALBLKLN           uint16 = 0x0009 // average block length
	DALPRIME           uint16 = 0x000A // primary space quantity
	DALSECND           uint16 = 0x000B // secondary space quantity
	DALDIR             uint16 = 0x000C // directory blocks
	DALRLSE            uint16 = 0x000D // release unused space
	DALSPFRM           uint16 = 0x000E // allocated space format
	DALROUND           uint16 = 0x000F // allocate whole cylinders
	DALVLSER           uint16 = 0x0010 // volume serial list
	DALPRIVT           uint16 = 0x0011 // private volume attribute
	DALVLSEQ           uint16 = 0x0012 // volume sequence number
	DALVLCNT           uint16 = 0x0013 // volume count
	DALVLRDS           uint16 = 0x0014 // volume reference data set
	DALUNIT            uint16 = 0x0015 // unit description
	DALUNCNT           uint16 = 0x0016 // device count
	DALPARAL           uint16 = 0x0017 // parallel mount
	DALSYSOU           uint16 = 0x0018 // SYSOUT class
	DALSPGNM           uint16 = 0x0019 // SYSOUT program name
	DALSFMNO           uint16 = 0x001A // SYSOUT form number
	DALOUTLM           uint16 = 0x001B // SYSOUT output limit
	DALCLOSE           uint16 = 0x001C // unallocate at close
	DALCOPYS           uint16 = 0x001D // SYSOUT copies
	DALLABEL           uint16 = 0x001E // volume label type
	DALDSSEQ           uint16 = 0x001F // data set sequence number
	DALPASPR           uint16 = 0x0020 // password protection
	DALINOUT           uint16 = 0x0021 // input only or output only
	DALEXPDT           uint16 = 0x0022 // expiration date yyddd
	DALRETPD           uint16 = 0x0023 // retention period
	DALDUMMY           uint16 = 0x0024 // dummy data set
	DALFCBIM           uint16 = 0x0025 // FCB image id
	DALFCBAV           uint16 = 0x0026 // FCB verify or align
	DALQNAME           uint16 = 0x0027 // TPROCESS macro name
	DALTERM            uint16 = 0x0028 // terminal allocation
	DALUCS             uint16 = 0x0029 // universal character set
	DALUFOLD           uint16 = 0x002A // UCS fold mode
	DALUVRFY           uint16 = 0x002B // UCS verify
	DALDCBDS           uint16 = 0x002C // DCB reference to data set
	DALDCBDD           uint16 = 0x002D // DCB reference to ddname
	DALBFALN           uint16 = 0x002E // buffer alignment
	DALBFTEK           uint16 = 0x002F // buffering technique
	DALBLKSZ           uint16 = 0x0030 // block size
	DALBUFIN           uint16 = 0x0031 // input buffers
	DALBUFL            uint16 = 0x0032 // buffer length
	DALBUFMX           uint16 = 0x0033 // maximum buffers
	DALBUFNO           uint16 = 0x0034 // DCB buffers
	DALBUFOF           uint16 = 0x0035 // buffer offset
	DALBUFOU           uint16 = 0x0036 // output buffers
	DALBUFRQ           uint16 = 0x0037 // get macro buffers
	DALBUFSZ           uint16 = 0x0038 // line buffer size
	DALCODE            uint16 = 0x0039 // paper tape code
	DALCPRI            uint16 = 0x003A // send/receive priority
	DALDEN             uint16 = 0x003B // tape density
	DALDSORG           uint16 = 0x003C // data set organization
	DALEROPT           uint16 = 0x003D // error options
	DALGNCP            uint16 = 0x003E // GAM I/O before wait
	DALINTVL           uint16 = 0x003F // polling interval
	DALKYLEN           uint16 = 0x0040 // key length
	DALLIMCT           uint16 = 0x0041 // search limit
	DALLRECL           uint16 = 0x0042 // logical record length
	DALMODE            uint16 = 0x0043 // card reader/punch mode
	DALNCP             uint16 = 0x0044 // read/write before check
	DALOPTCD           uint16 = 0x0045 // optional services
	DALPCIR            uint16 = 0x0046 // receiving PCI
	DALPCIS            uint16 = 0x0047 // sending PCI
	DALPRTSP           uint16 = 0x0048 // printer line spacing
	DALRECFM           uint16 = 0x0049 // record format
	DALRSRVF           uint16 = 0x004A // first buffer reserve
	DALRSRVS           uint16 = 0x004B // secondary buffer reserve
	DALSOWA            uint16 = 0x004C // TCAM user work area size
	DALSTACK           uint16 = 0x004D // stacker bin
	DALTHRSH           uint16 = 0x004E // message queue percentage
	DALTRTCH           uint16 = 0x004F // tape recording technique
	DALPASSW           uint16 = 0x0050 // data set password
	DALIPLTX           uint16 = 0x0051 // IPL text id
	DALPERMA           uint16 = 0x0052 // permanently allocated attribute
	DALCNVRT           uint16 = 0x0053 // convertible attribute
	DALDIAGN           uint16 = 0x0054 // OPEN/CLOSE/EOV diagnostic trace
	DALRTDDN           uint16 = 0x0055 // return ddname
	DALRTDSN           uint16 = 0x0056 // return dsname
	DALRTORG           uint16 = 0x0057 // return DSORG
	DALSUSER           uint16 = 0x0058 // SYSOUT destination node/workstation
	DALSHOLD           uint16 = 0x0059 // SYSOUT hold queue
	DALFUNC            uint16 = 0x005A // 3525 function
	DALFRID            uint16 = 0x005B // 3886 image id
	DALSSREQ           uint16 = 0x005C // subsystem request
	DALRTVOL           uint16 = 0x005D // return first volume serial
	DALMSVGP           uint16 = 0x005E // MSVGP
	DALSSNM            uint16 = 0x005F // subsystem name
	DALSSPRM           uint16 = 0x0060 // subsystem parameters
	DALPROT            uint16 = 0x0061 // RACF protect
	DALSSATT           uint16 = 0x0062 // subsystem attribute
	DALUSRID           uint16 = 0x0063 // SYSOUT user id
	DALBURST           uint16 = 0x0064 // burster-trimmer-stacker
	DALCHARS           uint16 = 0x0065 // character arrangement tables
	DALCOPYG           uint16 = 0x0066 // copy groups
	DALFFORM           uint16 = 0x0067 // flash forms overlay
	DALFCNT            uint16 = 0x0068 // flash count
	DALMMOD            uint16 = 0x0069 // copy modification module
	DALMTRC            uint16 = 0x006A // module table reference character
	DALLRECK           uint16 = 0x006B // LRECL in 1K increments
	DALDEFER           uint16 = 0x006C // defer mount until open
	DALEXPDL           uint16 = 0x006D // expiration date yyyyddd
	DALBRTKN           uint16 = 0x006E // spool browse token
	DALINCHG           uint16 = 0x006F // volume interchange
	DALOVAFF           uint16 = 0x0070 // override job affinity
	DALRTCTK           uint16 = 0x0071 // return SYSOUT client token
	DALKILO            uint16 = 0x0072 // BLKSIZE in kilobytes
	DALMEG             uint16 = 0x0073 // BLKSIZE in megabytes
	DALGIG             uint16 = 0x0074 // BLKSIZE in gigabytes
	DALUASSR           uint16 = 0x0075 // unauthorized subsystem request
	DALSMSHR           uint16 = 0x0076 // SMSHONOR
	DALUNQDS           uint16 = 0x0077 // uniquely allocated temporary data set
	DALRQOPZ           uint16 = 0x0078 // request IEFOPZ processing
	DALINSDD           uint16 = 0x0079 // insulated DD
	DALNOSEC           uint16 = 0x007A // bypass security checking
	DALRetInfo         uint16 = 0x007B // return allocation information
	DALRetIEFOPZnewDSN uint16 = 0x007C
	DALRetIEFOPZnewVol uint16 = 0x007D
	DALACODE           uint16 = 0x8001 // accessibility code
	DALOUTPT           uint16 = 0x8002 // OUTPUT statement reference
	DALCNTL            uint16 = 0x8003 // CNTL statement reference
	DALSTCL            uint16 = 0x8004 // storage class
	DALMGCL            uint16 = 0x8005 // management class
	DALDACL            uint16 = 0x8006 // data class
	DALRECO            uint16 = 0x800B // VSAM record organization
	DALKEYO            uint16 = 0x800C // key offset
	DALREFD            uint16 = 0x800D // copy DD specification
	DALSECM            uint16 = 0x800E // copy RACF profile
	DALLIKE            uint16 = 0x800F // model data set
	DALAVGR            uint16 = 0x8010 // average record unit
	DALDSNT            uint16 = 0x8012 // data set type
	DALSPIN            uint16 = 0x8013 // spin data set
	DALSEGM            uint16 = 0x8014 // segment page count
	DALPATH            uint16 = 0x8017 // z/OS UNIX pathname
	DALPOPT            uint16 = 0x8018 // z/OS UNIX file options
	DALPMDE            uint16 = 0x8019 // z/OS UNIX file access attributes
	DALPNDS            uint16 = 0x801A // path normal disposition
	DALPCDS            uint16 = 0x801B // path abnormal disposition
	DALRLS             uint16 = 0x801C // record-level sharing
	DALFDAT            uint16 = 0x801D // z/OS UNIX file organization
	DALLGST            uint16 = 0x801F // VSAM RLS log stream prefix
	DALDCCS            uint16 = 0x8020 // CCSID
	DALBSLM            uint16 = 0x8022 // block size limit
	DALKYL1            uint16 = 0x8023 // key label 1
	DALKYL2            uint16 = 0x8024 // key label 2
	DALKYC1            uint16 = 0x8025 // key encode 1
	DALKYC2            uint16 = 0x8026 // key encode 2
	DALEATT            uint16 = 0x8028 // extended attributes
	DALFRVL            uint16 = 0x8029 // FREEVOL
	DALSPI2            uint16 = 0x802A // spin interval
	DALSYML            uint16 = 0x802B // SYMLIST
	DALDSNV            uint16 = 0x802C // DSNTYPE version
	DALMAXG            uint16 = 0x802D // maximum PDSE member generations
	DALGDGO            uint16 = 0x802E // GDG-all concatenation order
	DALROAC            uint16 = 0x8030 // read-only device access
	DALROA2            uint16 = 0x8031 // read-only access serialization
	DALDKYL            uint16 = 0x8032 // data set encryption key label
)

// Text unit keys for verb 02 (dynamic unallocation).
const (
	DUNDDNAM uint16 = 0x0001 // ddname
	DUNDSNAM uint16 = 0x0002 // data set name
	DUNMEMBR uint16 = 0x0003 // member name
	DUNOVDSP uint16 = 0x0005 // overriding disposition
	DUNUNALC uint16 = 0x0007 // deallocate permanently allocated resource
	DUNREMOV uint16 = 0x0008 // remove in-use attribute only
	DUNOVSNH uint16 = 0x000A // overriding SYSOUT nohold
	DUNOVCLS uint16 = 0x0018 // overriding SYSOUT class
	DUNOVSUS uint16 = 0x0058 // overriding SYSOUT destination
	DUNOVSHQ uint16 = 0x0059 // overriding SYSOUT hold
	DUNOVUID uint16 = 0x0063 // overriding SYSOUT user id
	DUNINSDD uint16 = 0x0079 // insulated DD
	DUNNOSEC uint16 = 0x007A // bypass security checking
	DUNSPIN  uint16 = 0x8013 // overriding spin
	DUNPATH  uint16 = 0x8017 // z/OS UNIX pathname
	DUNOVPDS uint16 = 0x801A // overriding pathname disposition
)

// Text unit keys for verb 03 (dynamic concatenation) and verb 04 (deconcatenation).
const (
	DCCDDNAM uint16 = 0x0001 // ddnames to concatenate
	DCCPERMC uint16 = 0x0004 // permanently concatenated
	DDCDDNAM uint16 = 0x0001 // ddname to deconcatenate
)

// Text unit keys for verb 07 (information retrieval).
const (
	DINDDNAM uint16 = 0x0001 // input ddname
	DINDSNAM uint16 = 0x0002 // input data set name
	DINRTDDN uint16 = 0x0004 // return ddname
	DINRTDSN uint16 = 0x0005 // return data set name
	DINRTMEM uint16 = 0x0006 // return member name
	DINRTSTA uint16 = 0x0007 // return status
	DINRTNDP uint16 = 0x0008 // return normal disposition
	DINRTCDP uint16 = 0x0009 // return conditional disposition
	DINRTORG uint16 = 0x000A // return DSORG
	DINRTLIM uint16 = 0x000B // return count to not-in-use limit
	DINRTATT uint16 = 0x000C // return allocation attributes
	DINRTLST uint16 = 0x000D // return last entry indicator
	DINRTTYP uint16 = 0x000E // return data set type
	DINRELNO uint16 = 0x000F // relative request number
	DINRTVOL uint16 = 0x0010 // return first volume serial
	DINRTDDX uint16 = 0x0011 // return extended ddname
	DINRLPOS uint16 = 0x0012 // return position in concatenation
	DINRPNAM uint16 = 0x0013 // return SYSOUT program name
	DINPATH  uint16 = 0x8017 // input pathname
)

// Parameter values used with allocation and unallocation text units.
const (
	// DALSTATS data set status.
	StatusOld byte = 0x01
	StatusMod byte = 0x02
	StatusNew byte = 0x04
	StatusShr byte = 0x08

	// DALNDISP, DALCDISP, DUNOVDSP, DALPNDS, DALPCDS, DUNOVPDS.
	DispUncatlg byte = 0x01
	DispCatlg   byte = 0x02
	DispDelete  byte = 0x04
	DispKeep    byte = 0x08

	// DALSPFRM allocated space format.
	SpaceAlx    byte = 0x02
	SpaceMxig   byte = 0x04
	SpaceContig byte = 0x08

	// DALLABEL label type.
	LabelNL  byte = 0x01
	LabelSL  byte = 0x02
	LabelNSL byte = 0x04
	LabelSUL byte = 0x0A
	LabelBLP byte = 0x10
	LabelLTM byte = 0x21
	LabelAL  byte = 0x40
	LabelAUL byte = 0x48

	// DALINOUT input/output only.
	InOutInput  byte = 0x80
	InOutOutput byte = 0x40

	// DALEXPDT/DALEXPDL are EBCDIC digits; DALRETPD is binary.

	// DALBFALN buffer alignment.
	BFAlnFullword byte = 0x01
	BFAlnDouble   byte = 0x02

	// DALBFTEK buffering technique.
	BFTekDynamic  byte = 0x08
	BFTekExchange byte = 0x10
	BFTekRecord   byte = 0x20
	BFTekSimple   byte = 0x40
	BFTekArea     byte = 0x60

	// DALDEN tape density (TSO DEN values 0..4).
	Den200  byte = 0x03
	Den556  byte = 0x43
	Den800  byte = 0x83
	Den1600 byte = 0xC3
	Den6250 byte = 0xD3
)

// 16-bit DSORG values (DALDSORG).
const (
	DSOrgVSAM16 uint16 = 0x0008
	DSOrgGS16   uint16 = 0x0080
	DSOrgPO16   uint16 = 0x0200
	DSOrgPOU16  uint16 = 0x0300
	DSOrgMQ16   uint16 = 0x0400
	DSOrgCQ16   uint16 = 0x0800
	DSOrgCX16   uint16 = 0x1000
	DSOrgDA16   uint16 = 0x2000
	DSOrgDAU16  uint16 = 0x2100
	DSOrgPS16   uint16 = 0x4000
	DSOrgPSU16  uint16 = 0x4100
	DSOrgIS16   uint16 = 0x8000
	DSOrgISU16  uint16 = 0x8100
)

const (
	// DALEROPT error options.
	ErOptT   byte = 0x10
	ErOptABE byte = 0x20
	ErOptSKP byte = 0x40
	ErOptACC byte = 0x80

	// DALRECFM record format bits (sum the values).
	RecFM_M byte = 0x02 // machine control characters
	RecFM_A byte = 0x04 // ASA control characters
	RecFM_S byte = 0x08 // standard fixed or spanned variable
	RecFM_B byte = 0x10 // blocked
	RecFM_D byte = 0x20 // variable ASCII (D) or track overflow (T)
	RecFM_V byte = 0x40 // variable
	RecFM_F byte = 0x80 // fixed
	RecFM_U byte = 0xC0 // undefined

	// DALTRTCH recording technique.
	TRTCHNonCompact byte = 0x04
	TRTCHCompact    byte = 0x08
	TRTCHC          byte = 0x13
	TRTCHE          byte = 0x23
	TRTCHET         byte = 0x2B
	TRTCHT          byte = 0x3B

	// DALAVGR allocation unit.
	AvgrU byte = 0x80
	AvgrK byte = 0x40
	AvgrM byte = 0x20

	// DALRECO VSAM record organization.
	RecOrgKS byte = 0x80
	RecOrgES byte = 0x40
	RecOrgRR byte = 0x20
	RecOrgLS byte = 0x10

	// DALDSNT data set type.
	DSNTypeLibrary byte = 0x80
	DSNTypePDS     byte = 0x40
	DSNTypePipe    byte = 0x20
	DSNTypeHFS     byte = 0x10
	DSNTypeExtReq  byte = 0x08
	DSNTypeExtPref byte = 0x04
	DSNTypeBasic   byte = 0x02
	DSNTypeLarge   byte = 0x01

	// DALSPIN and DUNSPIN.
	SpinUnalloc byte = 0x80
	SpinNo      byte = 0x40

	// DALFDAT z/OS UNIX file organization.
	FileDataBinary byte = 0x80
	FileDataText   byte = 0x40
	FileDataRecord byte = 0x20

	// DALRLS record-level sharing.
	RLSNRI byte = 0x80
	RLSCR  byte = 0x40
	RLSCRE byte = 0x20

	// DALEATT extended attributes.
	EAttrNo  byte = 0x01
	EAttrOpt byte = 0x02

	// DALFRVL FREEVOL.
	FreeVolEnd byte = 0x01
	FreeVolEOV byte = 0x02

	// DALGDGO GDG-all order.
	GDGUseCatlg byte = 0x80
	GDGLIFO     byte = 0x40
	GDGFIFO     byte = 0x20

	// DALROAC and DALROA2.
	ROAccessAllow    byte = 0x01
	ROAccessDisallow byte = 0x02
	ROA2ExtLock      byte = 0x01
	ROA2TrkLock      byte = 0x02

	// DALBURST.
	BurstYes byte = 0x02
	BurstNo  byte = 0x04
)

// 32-bit PATHOPTS values (DALPOPT, DUNSPIN etc.).
const (
	PathOptOSync     uint32 = 0x00000100
	PathOptOCreat    uint32 = 0x00000080
	PathOptOExcl     uint32 = 0x00000040
	PathOptONoctty   uint32 = 0x00000020
	PathOptOTrunc    uint32 = 0x00000010
	PathOptOAppend   uint32 = 0x00000008
	PathOptONonblock uint32 = 0x00000004
	PathOptORdwr     uint32 = 0x00000003
	PathOptORdonly   uint32 = 0x00000002
	PathOptOWronly   uint32 = 0x00000001
)

// 32-bit PATHMODE values (DALPMDE).
const (
	PathModeSISUID uint32 = 0x00000800
	PathModeSISGID uint32 = 0x00000400
	PathModeSIRUSR uint32 = 0x00000100
	PathModeSIWUSR uint32 = 0x00000080
	PathModeSIXUSR uint32 = 0x00000040
	PathModeSIRWXU uint32 = 0x000001C0
	PathModeSIRGRP uint32 = 0x00000020
	PathModeSIWGRP uint32 = 0x00000010
	PathModeSIXGRP uint32 = 0x00000008
	PathModeSIRWXG uint32 = 0x00000038
	PathModeSIROTH uint32 = 0x00000004
	PathModeSIWOTH uint32 = 0x00000002
	PathModeSIXOTH uint32 = 0x00000001
	PathModeSIRWXO uint32 = 0x00000007
)
