package ir

import (
	"errors"
	encoder_bedrock_block_props "neomega-blocks/encode-decode/encoder-bedrock-block-props"
	nbt "neomega-nbt"
	seq_io "neomega-nbt/seq-io"
)

func (e *StateEncoder) WriteType(t nbt.TagType) error {
	if e.BedrockBlockPropsEncoder.W == nil {
		e.BedrockBlockPropsEncoder.W = seq_io.NewSliceGrowWriter(nil)
	}
	return e.BedrockBlockPropsEncoder.WriteType(t)
}

var errInvalidRootType = errors.New("root type must be compound")
var errInvalidRootTag = errors.New("root tag must be empty")
var errInvalidOperate = errors.New("invalid operate")

type blockEncState uint8

const (
	blockEncExpectRootType blockEncState = iota
	blockEncExpectRootTag
	blockEncExpectField
	blockEncExpectNameTag
	blockEncExpectStatesTag
	blockEncExpectNameValue
	blockEncInStates
)

// 状态机流程：
//   - blockEncExpectRootType -> blockEncExpectRootTag (TagCompound)
//   - blockEncExpectRootTag  -> blockEncExpectField ("")
//   - blockEncExpectField    -> blockEncExpectNameTag (TagString) -> blockEncExpectNameValue ("name") -> WriteString -> blockEncExpectField
//   - blockEncExpectField    -> blockEncExpectStatesTag (TagCompound) -> blockEncInStates ("states") -> propsEnc -> WriteEnd -> blockEncExpectField
//   - blockEncExpectField    -> WriteEnd (结束并整理 states)

func (e *BlockEncoder) WriteType(t nbt.TagType) error {
	switch e.state {
	case blockEncExpectRootType:
		if t != nbt.TagCompound {
			return errInvalidRootType
		}
		e.state = blockEncExpectRootTag
		return nil
	case blockEncExpectField:
		switch t {
		case nbt.TagString:
			e.state = blockEncExpectNameTag
			return nil
		case nbt.TagCompound:
			e.state = blockEncExpectStatesTag
			return nil
		default:
			return errInvalidOperate
		}
	case blockEncInStates:
		return e.propsEnc.WriteType(t)
	}
	return errInvalidOperate
}

func (e *BlockEncoder) WriteTag(tag string) (err error) {
	switch e.state {
	case blockEncExpectRootTag:
		if tag != "" {
			return errInvalidRootTag
		}
		e.state = blockEncExpectField
		return nil
	case blockEncExpectNameTag:
		if tag == "name" {
			e.state = blockEncExpectNameValue
			return nil
		}
		return errInvalidOperate
	case blockEncExpectStatesTag:
		if tag == "states" {
			e.state = blockEncInStates
			e.propsEnc = encoder_bedrock_block_props.BedrockBlockPropsEncoder[*seq_io.SliceGrowWriter]{
				W: seq_io.NewSliceGrowWriter(nil),
			}
			if err = e.propsEnc.WriteType(nbt.TagCompound); err != nil {
				return err
			}
			return e.propsEnc.WriteTag("")
		}
		return errInvalidOperate
	case blockEncInStates:
		return e.propsEnc.WriteTag(tag)
	}
	return errInvalidOperate
}

func (e *BlockEncoder) WriteEmptyListMark() error {
	return errInvalidOperate
}

func (e *BlockEncoder) WriteLen(len uint32) error {
	return errInvalidOperate
}

func (e *BlockEncoder) WriteEnd() error {
	switch e.state {
	case blockEncExpectField:
		props := IRStates("[]")
		if e.propsEnc.W != nil {
			props = IRStates(e.propsEnc.W.Bytes()).Tidy()
		}
		e.block = e.block + " " + string(props)
		return nil
	case blockEncInStates:
		if err := e.propsEnc.WriteEnd(); err != nil {
			return err
		}
		e.state = blockEncExpectField
		return nil
	}
	return errInvalidOperate
}

func (e *BlockEncoder) WriteInt8(i int8) (err error) {
	return e.propsEnc.WriteInt8(i)
}

func (e *BlockEncoder) WriteInt32(i int32) (err error) {
	return e.propsEnc.WriteInt32(i)
}

func (e *BlockEncoder) WriteString(v string) (err error) {
	switch e.state {
	case blockEncExpectNameValue:
		e.state = blockEncExpectField
		e.block = v
		return nil
	case blockEncInStates:
		return e.propsEnc.WriteString(v)
	default:
		return errInvalidOperate
	}
}

func (e *BlockEncoder) WriteInt16(int16) (err error) {
	return errInvalidOperate
}

func (e *BlockEncoder) WriteInt64(i int64) (err error) {
	return e.WriteInt32(int32(i))
}

func (e *BlockEncoder) WriteFloat32(float32) (err error) {
	return errInvalidOperate
}

func (e *BlockEncoder) WriteFloat64(float64) (err error) {
	return errInvalidOperate
}
