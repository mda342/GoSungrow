package queryDeviceRealTimeDataByPsKeys

import (
	"github.com/MickMake/GoSungrow/iSolarCloud/AppService/queryDeviceList"
	"github.com/MickMake/GoSungrow/iSolarCloud/api"
	"github.com/MickMake/GoSungrow/iSolarCloud/api/GoStruct"
	"github.com/MickMake/GoSungrow/iSolarCloud/api/GoStruct/valueTypes"

	"fmt"
	"strings"
)

// The legacy realtime endpoint is rejected for this account. Route through
// queryDeviceList using the ps_id derived from the requested ps_key.
const Url = "/v1/devService/queryDeviceList"
const Disabled = false
const EndPointName = "AppService.queryDeviceRealTimeDataByPsKeys"

type RequestData struct {
	PsKeyList valueTypes.String `json:"ps_key_list" required:"true"`
}

func (rd *RequestData) IsValid() error {
	err := GoStruct.VerifyOptionsRequired(*rd)
	if err != nil {
		return err
	}

	psKey := valueTypes.SetPsKeyString(rd.PsKeyList.String())
	if psKey.Error != nil {
		return psKey.Error
	}
	if psKey.PsId == "" {
		return fmt.Errorf("invalid PsKeyList value")
	}
	return nil
}

func (rd RequestData) Help() string {
	ret := fmt.Sprintf("")
	return ret
}

type ResultData = queryDeviceList.ResultData

func (e *EndPoint) GetData() api.DataMap {
	// The response is a queryDeviceList result; reuse its data mapping logic.
	list := queryDeviceList.EndPoint{}
	list.Response.ResultData = e.Response.ResultData

	psKey := e.Request.PsKeyList.String()
	if psID := psIDFromPsKey(psKey); psID.String() != "" {
		list.Request.PsId = psID
	}
	if psKey != "" {
		filtered := make([]queryDeviceList.Device, 0, len(list.Response.ResultData.PageList))
		for _, device := range list.Response.ResultData.PageList {
			if device.PsKey.String() == psKey {
				filtered = append(filtered, device)
			}
		}
		if len(filtered) > 0 {
			list.Response.ResultData.PageList = filtered
			list.Response.ResultData.RowCount = valueTypes.SetIntegerValue(int64(len(filtered)))
		}
	}

	if len(list.Response.ResultData.PageList) > 0 {
		list.Request.PsId = list.Response.ResultData.PageList[0].PsId
	}
	ret := list.GetData()
	ret.EndPoint = *e
	return ret
}

func psIDFromPsKey(psKey string) valueTypes.PsId {
	psKey = strings.TrimSpace(psKey)
	if psKey == "" {
		return valueTypes.PsId{}
	}
	return valueTypes.SetPsIdString(strings.Split(psKey, "_")[0])
}
