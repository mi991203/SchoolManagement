"""Normalize generated OpenAPI to the documented HTTP transport contract."""
import json
from pathlib import Path
p=Path('docs/school/v1/school.swagger.json')
d=json.loads(p.read_text())
d['info']['title']='School Management API'
d['info']['version']='v1'
d['info']['description']='No authentication. Snake case only; unknown/read-only fields and explicit null are rejected. PATCH omission preserves values. See docs/api.md.'
d['definitions']['APIError']={'type':'object','properties':{'error':{'type':'object','required':['reason','message','fields'],'properties':{'reason':{'type':'string'},'message':{'type':'string'},'fields':{'type':'array','items':{'type':'object','properties':{'field':{'type':'string'},'message':{'type':'string'}}}}}}}}
for path,methods in d['paths'].items():
 for method,op in methods.items():
  if method=='post':op['responses']['201']=op['responses'].pop('200')
  if method=='delete':op['responses'].pop('200',None);op['responses']['204']={'description':'Deleted. No response body.'}
  op['responses']['default']={'description':'Structured API error; see reason for business cause.','schema':{'$ref':'#/definitions/APIError'}}
  for code,desc in [('400','Invalid input'),('404','Resource or parent not found'),('409','Unique conflict or failed business precondition'),('500','Internal error (sanitized)')]:op['responses'][code]={'description':desc,'schema':{'$ref':'#/definitions/APIError'}}
  for q in op.get('parameters',[]):
   if q['name']=='page':q.update(minimum=1,default=1)
   if q['name']=='page_size':q.update(minimum=1,maximum=100,default=20)
for name,schema in d['definitions'].items():
 props=schema.get('properties',{})
 if 'Request' in name or name.endswith('Body'):schema['additionalProperties']=False
 if name.startswith('v1Create'):
  schema['required']=[k for k in props if k!='address']
 for field,prop in props.items():
  if field in ['id','school_id','class_id']:prop.update(pattern='^[1-9][0-9]*$',description='Unsigned 64-bit ID encoded as decimal string.')
  if field in ['name','code','grade','student_no','address']:
   prop.update(maxLength={'name':100,'code':64,'grade':32,'student_no':64,'address':255}[field],minLength=0 if field=='address' else 1)
 if name in ['v1School','v1Class','v1Student']:
  for k in ['id','created_at','updated_at']+(['school_id'] if name=='v1Student' else []):props[k]['readOnly']=True
p.write_text(json.dumps(d,ensure_ascii=False,indent=2)+'\n')
