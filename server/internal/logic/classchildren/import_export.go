package classchildren

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/google/uuid"

	"github.com/xuri/excelize/v2"

	api "xygo/api/admin"
	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/model/entity"
)

const importTokenPrefix = "import_token:"
const importTokenTTL = 600

func (s *sClassChildren) ImportTemplate(ctx context.Context, classId uint64) (*api.ClassChildrenImportTemplateRes, error) {
	if err := s.checkPermission(ctx, classId); err != nil {
		return nil, err
	}

	f := excelize.NewFile()
	defer f.Close()

	sheetName := "幼儿导入模板"
	f.SetSheetName(f.GetSheetName(0), sheetName)

	headers := []string{"幼儿编号", "用户名", "姓名", "性别(0未知/1男/2女)", "身份证号(选填)", "密码(6-20位)"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, h)
	}

	exampleRow := []string{"C20260001", "student001", "张三", "1", "", "123456"}
	for i, v := range exampleRow {
		cell, _ := excelize.CoordinatesToCellName(i+1, 2)
		f.SetCellValue(sheetName, cell, v)
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}

	return &api.ClassChildrenImportTemplateRes{File: buf.Bytes()}, nil
}

func (s *sClassChildren) ImportCheck(ctx context.Context, classId uint64, fileBytes []byte) (*api.ClassChildrenImportCheckRes, error) {
	if err := s.checkPermission(ctx, classId); err != nil {
		return nil, err
	}

	var classInfo *entity.ClassInfo
	err := dao.ClassInfo.Ctx(ctx).Where("dept_id", classId).Scan(&classInfo)
	if err != nil {
		return nil, err
	}
	if classInfo == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "班级不存在")
	}

	f, err := excelize.OpenReader(bytes.NewReader(fileBytes))
	if err != nil {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "无法解析Excel文件")
	}
	defer f.Close()

	sheetName := f.GetSheetName(0)
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "无法读取Excel数据")
	}

	if len(rows) < 2 {
		return &api.ClassChildrenImportCheckRes{
			Valid:     false,
			TotalRows: 0,
			ValidRows: 0,
			ErrorRows: []api.ImportErrorItem{{Row: 0, Field: "file", Message: "文件无数据行"}},
		}, nil
	}

	var errorRows []api.ImportErrorItem
	var validData []map[string]interface{}
	validCount := 0

	for rowIdx := 1; rowIdx < len(rows); rowIdx++ {
		row := rows[rowIdx]
		if len(row) < 6 {
			errorRows = append(errorRows, api.ImportErrorItem{
				Row:     rowIdx + 1,
				Field:   "row",
				Message: "该行数据不完整",
			})
			continue
		}

		childNo := row[0]
		username := row[1]
		fullName := row[2]
		genderStr := row[3]
		idCard := row[4]
		password := row[5]

		rowErrors := validateImportRow(childNo, username, fullName, genderStr, idCard, password)
		if len(rowErrors) > 0 {
			for _, e := range rowErrors {
				errorRows = append(errorRows, api.ImportErrorItem{
					Row:     rowIdx + 1,
					Field:   e.field,
					Message: e.message,
				})
			}
			continue
		}

		dupCount, _ := dao.Child.Ctx(ctx).
			Where("school_dept_id", classInfo.SchoolDeptId).
			Where("child_no", childNo).
			Count()
		if dupCount > 0 {
			errorRows = append(errorRows, api.ImportErrorItem{
				Row:     rowIdx + 1,
				Field:   "childNo",
				Message: "同一学校内幼儿编号已存在",
			})
			continue
		}

		gender := 0
		if genderStr == "1" {
			gender = 1
		} else if genderStr == "2" {
			gender = 2
		}

		validData = append(validData, map[string]interface{}{
			"child_no":       childNo,
			"username":       username,
			"full_name":      fullName,
			"gender":         gender,
			"id_card":        idCard,
			"password":       password,
			"class_dept_id":  classId,
			"school_dept_id": classInfo.SchoolDeptId,
		})
		validCount++
	}

	importToken := ""
	if validCount > 0 && len(errorRows) == 0 {
		importToken = uuid.New().String()
		tokenKey := importTokenPrefix + importToken
		dataJSON, _ := json.Marshal(validData)
		err = g.Redis().SetEX(ctx, tokenKey, string(dataJSON), int64(importTokenTTL))
		if err != nil {
			return nil, err
		}
	}

	return &api.ClassChildrenImportCheckRes{
		Valid:       len(errorRows) == 0 && validCount > 0,
		TotalRows:   len(rows) - 1,
		ValidRows:   validCount,
		ErrorRows:   errorRows,
		ImportToken: importToken,
	}, nil
}

func (s *sClassChildren) ImportCommit(ctx context.Context, classId uint64, importToken string) (*api.ClassChildrenImportCommitRes, error) {
	if err := s.checkPermission(ctx, classId); err != nil {
		return nil, err
	}

	tokenKey := importTokenPrefix + importToken
	dataStr, err := g.Redis().Get(ctx, tokenKey)
	if err != nil {
		return nil, err
	}
	if dataStr.String() == "" {
		return nil, gerror.NewCode(consts.CodeImportTokenInvalid, "导入令牌无效或已过期")
	}

	var validData []map[string]interface{}
	err = json.Unmarshal(dataStr.Bytes(), &validData)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeImportTokenInvalid, "导入数据解析失败")
	}

	var classInfo *entity.ClassInfo
	err = dao.ClassInfo.Ctx(ctx).Where("dept_id", classId).Scan(&classInfo)
	if err != nil {
		return nil, err
	}
	if classInfo == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "班级不存在")
	}

	var errors []string
	count := 0

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, item := range validData {
			passwordHash, err := hashPassword(item["password"].(string))
			if err != nil {
				errors = append(errors, "密码哈希失败: "+item["username"].(string))
				continue
			}

			_, err = tx.Model("xy_child").Insert(g.Map{
				"class_dept_id":  item["class_dept_id"],
				"school_dept_id": item["school_dept_id"],
				"child_no":       item["child_no"],
				"username":       item["username"],
				"password_hash":  passwordHash,
				"full_name":      item["full_name"],
				"gender":         item["gender"],
				"id_card":        item["id_card"],
				"status":         1,
				"create_time":    gtime.Now().Unix(),
			})
			if err != nil {
				errors = append(errors, "插入失败: "+item["username"].(string)+" - "+err.Error())
				return err
			}
			count++
		}

		if count > 0 {
			_, err = tx.Model("xy_class_info").Where("dept_id", classId).Increment("current_students", count)
			if err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		return &api.ClassChildrenImportCommitRes{
			Success: false,
			Count:   0,
			Errors:  errors,
		}, nil
	}

	_, _ = g.Redis().Del(ctx, tokenKey)

	return &api.ClassChildrenImportCommitRes{
		Success: true,
		Count:   count,
		Errors:  errors,
	}, nil
}

func (s *sClassChildren) Export(ctx context.Context, classId uint64, childIds []uint64) (*api.ClassChildrenExportRes, error) {
	if err := s.checkPermission(ctx, classId); err != nil {
		return nil, err
	}

	query := dao.Child.Ctx(ctx).Where("class_dept_id", classId)
	if len(childIds) > 0 {
		query = query.WhereIn("id", childIds)
	}

	var children []entity.Child
	err := query.OrderAsc("id").Scan(&children)
	if err != nil {
		return nil, err
	}

	f := excelize.NewFile()
	defer f.Close()

	sheetName := "幼儿数据"
	f.SetSheetName(f.GetSheetName(0), sheetName)

	headers := []string{"幼儿编号", "用户名", "姓名", "性别", "身份证号", "状态", "头像"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, h)
	}

	for rowIdx, c := range children {
		rowNum := rowIdx + 2
		f.SetCellValue(sheetName, cellName(1, rowNum), c.ChildNo)
		f.SetCellValue(sheetName, cellName(2, rowNum), c.Username)
		f.SetCellValue(sheetName, cellName(3, rowNum), c.FullName)
		genderText := "未知"
		if c.Gender == 1 {
			genderText = "男"
		} else if c.Gender == 2 {
			genderText = "女"
		}
		f.SetCellValue(sheetName, cellName(4, rowNum), genderText)
		f.SetCellValue(sheetName, cellName(5, rowNum), c.IdCard)
		statusText := "禁用"
		if c.Status == 1 {
			statusText = "启用"
		}
		f.SetCellValue(sheetName, cellName(6, rowNum), statusText)
		f.SetCellValue(sheetName, cellName(7, rowNum), c.AvatarUrl)
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}

	return &api.ClassChildrenExportRes{File: buf.Bytes()}, nil
}

type importRowError struct {
	field   string
	message string
}

func validateImportRow(childNo, username, fullName, genderStr, idCard, password string) []importRowError {
	var errs []importRowError
	if childNo == "" {
		errs = append(errs, importRowError{"childNo", "幼儿编号不能为空"})
	}
	if username == "" {
		errs = append(errs, importRowError{"username", "用户名不能为空"})
	}
	if fullName == "" {
		errs = append(errs, importRowError{"fullName", "姓名不能为空"})
	}
	if genderStr != "0" && genderStr != "1" && genderStr != "2" {
		errs = append(errs, importRowError{"gender", "性别必须为0/1/2"})
	}
	if idCard != "" && len(idCard) != 18 {
		errs = append(errs, importRowError{"idCard", "身份证号必须为18位"})
	}
	if len(password) < 6 || len(password) > 20 {
		errs = append(errs, importRowError{"password", "密码长度应为6-20位"})
	}
	return errs
}

func cellName(col, row int) string {
	name, _ := excelize.CoordinatesToCellName(col, row)
	return name
}
